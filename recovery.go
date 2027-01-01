package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const backupDir = data + "Backup/"
const retentionFile = data + "retention"
const journal = data + "restore.pending"

var backupName = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}\.[0-9]{9}-v1-(manual|apply|setup|restore|profiles)$`)

type recoveryPoint struct {
	ID, Kind string
	Time     time.Time
	Profiles int
	Active   string
	Valid    bool
}
type librarySnapshot struct {
	Schema   int
	Library  json.RawMessage
	Checksum string
}

func retention() int {
	n, _ := strconv.Atoi(contents(retentionFile))
	if n < 3 || n > 50 {
		return 15
	}
	return n
}
func managedIDs() ([]string, error) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, f := range entries {
		id, ok := strings.CutSuffix(f.Name(), ".json")
		if ok && f.Type().IsRegular() && backupName.MatchString(id) {
			ids = append(ids, id)
		}
	}
	slices.Reverse(ids)
	return ids, nil
}
func loadSnapshot(id string) (DB, error) {
	var d DB
	if !backupName.MatchString(id) {
		return d, errors.New("backup.invalid")
	}
	f, e := os.OpenInRoot(backupDir, id+".json")
	if e != nil {
		return d, e
	}
	defer f.Close()
	var s librarySnapshot
	raw, e := io.ReadAll(io.LimitReader(f, 64<<20))
	if e != nil || json.Unmarshal(raw, &s) != nil || s.Schema != 1 || digest(string(s.Library)) != s.Checksum {
		return d, errors.New("backup.invalid")
	}
	dec := json.NewDecoder(bytes.NewReader(s.Library))
	dec.DisallowUnknownFields()
	if dec.Decode(&d) != nil || len(d.Profiles) < 10 {
		return DB{}, errors.New("backup.invalid")
	}
	return d, nil
}
func backupList() (any, error) {
	ids, err := managedIDs()
	if err != nil {
		return nil, err
	}
	list := []recoveryPoint{}
	for _, id := range ids {
		parts := backupName.FindStringSubmatch(id)
		when, _ := time.ParseInLocation("20060102-150405.000000000", id[:25], time.Local)
		d, e := loadSnapshot(id)
		item := recoveryPoint{ID: id, Kind: parts[1], Time: when, Profiles: len(d.Profiles), Valid: e == nil}
		if d.Active != nil {
			item.Active = d.Active.Name
		}
		list = append(list, item)
	}
	return map[string]any{"Items": list, "Limit": retention()}, nil
}

// Do not rotate out older restore points on unchanged retries.
func sameApplyBackup(snapshot, conf []byte) bool {
	ids, err := managedIDs()
	if err != nil || len(ids) == 0 || !strings.HasSuffix(ids[0], "-apply") {
		return false
	}
	for ext, want := range map[string][]byte{".json": snapshot, ".conf": conf} {
		f, err := os.OpenInRoot(backupDir, ids[0]+ext)
		if err != nil {
			return false
		}
		got, err := io.ReadAll(io.LimitReader(f, int64(len(want))+1))
		f.Close()
		if err != nil || !bytes.Equal(got, want) {
			return false
		}
	}
	_, err = loadSnapshot(ids[0])
	return err == nil
}

func checkpoint(kind string) error {
	// Back up the on-disk library, including keys unknown to this build.
	raw, e := os.ReadFile(dbfile)
	if e != nil {
		return e
	}
	compact, err := json.Marshal(json.RawMessage(raw))
	if err != nil {
		return errors.New("backup.invalid")
	}
	rec := librarySnapshot{1, compact, digest(string(compact))}
	b, e := json.Marshal(rec)
	if e != nil {
		return e
	}
	if len(b) >= 64<<20 {
		return errors.New("backup.large")
	}
	stem := time.Now().Format("20060102-150405.000000000") + "-v1-" + kind
	if !backupName.MatchString(stem) {
		return errors.New("backup.invalid")
	}
	conf, e := os.ReadFile("trofeo.conf")
	if e != nil {
		return e
	}
	if kind == "apply" && sameApplyBackup(b, conf) {
		return nil
	}
	if e = write(backupDir+stem+".conf", string(conf)); e != nil {
		return e
	}
	if e = write(backupDir+stem+".json", string(b)); e != nil {
		os.Remove(backupDir + stem + ".conf")
		return e
	}
	if _, e = loadSnapshot(stem); e != nil {
		return e
	}
	return nil
}
func trimPoints() error {
	ids, e := managedIDs()
	if e != nil {
		return e
	}
	for _, id := range ids[min(retention(), len(ids)):] {
		for _, ext := range []string{".conf", ".json"} {
			if e = os.Remove(backupDir + id + ext); e != nil && !os.IsNotExist(e) {
				return e
			}
		}
	}
	return nil
}
func validateLibrary(d DB) error {
	factoryProfiles := libraryDefaults(d)
	if !d.archiveValid() || len(d.Profiles) < len(factoryProfiles) {
		return errors.New("backup.invalid")
	}
	seen := map[string]bool{}
	for i, p := range d.Profiles {
		if seen[p.ID] || (i < len(factoryProfiles) && p.ID != factoryProfiles[i].ID) || (i >= len(factoryProfiles) && !strings.HasPrefix(p.ID, "user-")) || p.C == nil || p.Other == nil || p.Other.C == nil {
			return errors.New("backup.invalid")
		}
		seen[p.ID] = true
		if e := validate(d.resolveSensors(p)); e != nil {
			return fmt.Errorf("%s · %w", p.Name, e)
		}
		if p.Other.C["orientation"] == p.C["orientation"] || p.Other.C["orientation"] == "" || p.C["orientation"] == "" {
			return errors.New("backup.invalid")
		}
		p.C = maps.Clone(p.C)
		for _, k := range []string{"layout", "tiles", "background_fit", "background_position", "background_offset_x", "background_offset_y"} {
			delete(p.C, k)
		}
		maps.Copy(p.C, p.Other.C)
		p.Layout = p.Other.Layout
		if e := validate(d.resolveSensors(p)); e != nil {
			return fmt.Errorf("%s · %w", p.Name, e)
		}
	}
	if d.Active != nil {
		if !seen[d.Active.ID] || d.Active.C == nil {
			return errors.New("backup.invalid")
		}
		return validate(*d.Active)
	}
	return nil
}

// Fixed targets only. A journal left by an interrupted restore is replayed at startup.
type restoreJournal struct {
	Profiles, Conf, Layout []byte
	ID                     string
	HadLayout              bool
}

func rollbackRestore() error {
	raw, e := os.ReadFile(journal)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	var j restoreJournal
	if json.Unmarshal(raw, &j) != nil || !json.Valid(j.Profiles) || j.Conf == nil || (j.ID != "" && !idRE.MatchString(j.ID)) {
		return errors.New("backup.journal")
	}
	if j.ID != "" {
		file := Profile{ID: j.ID}.layoutFile()
		if j.HadLayout {
			e = write(file, string(j.Layout))
		} else {
			e = os.Remove(file)
			if os.IsNotExist(e) {
				e = nil
			}
		}
		if e != nil {
			return e
		}
	}
	if e = write("trofeo.conf", string(j.Conf)); e != nil {
		return e
	}
	if e = write(dbfile, string(j.Profiles)); e != nil {
		return e
	}
	return os.Remove(journal)
}
func restorePoint(id string) error { return restoreWith(id, write) }
func restoreWith(id string, put func(string, string) error) error {
	if displayActive() {
		return errors.New("backup.running")
	}
	d, e := loadSnapshot(id)
	if e != nil {
		return e
	}
	if e = validateLibrary(d); e != nil {
		return e
	}
	d, _ = migrateLibrary(d)
	if db.Active != nil && !current() {
		return errors.New("backup.external")
	}
	if e = checkpoint("restore"); e != nil {
		return e
	}
	var j restoreJournal
	if j.Profiles, e = os.ReadFile(dbfile); e != nil {
		return e
	}
	if j.Conf, e = os.ReadFile("trofeo.conf"); e != nil {
		return e
	}
	if d.Active != nil && d.Active.C["layout"] == "custom" {
		j.ID = d.Active.ID
		j.Layout, e = os.ReadFile(d.Active.layoutFile())
		if e != nil && !os.IsNotExist(e) {
			return e
		}
		j.HadLayout = e == nil
	}
	raw, e := json.Marshal(j)
	if e != nil {
		return e
	}
	if e = write(journal, string(raw)); e != nil {
		return e
	}
	fail := func(err error) error { return errors.Join(err, rollbackRestore()) }
	d.Version = db.Version + 1
	if d.Active != nil {
		p := *d.Active
		if j.ID != "" {
			if e = put(p.layoutFile(), draw(p.Layout, nil, nil, p.Warn, "START")); e != nil {
				return fail(e)
			}
		}
		conf := p.conf() // Rebind session-only Linux URLs instead of replaying old credentials.
		d.Hash = digest(conf)
		if e = put("trofeo.conf", conf); e != nil {
			return fail(e)
		}
	} else {
		d.Hash = ""
	}
	b, e := json.MarshalIndent(d, "", "  ")
	if e != nil {
		return fail(e)
	}
	if e = put(dbfile, string(b)); e != nil {
		return fail(e)
	}
	if !bytes.Equal(b, []byte(contents(dbfile))) || d.Active != nil && digest(contents("trofeo.conf")) != d.Hash {
		return fail(errors.New("backup.verify"))
	}
	if e = os.Remove(journal); e != nil {
		return fail(e)
	}
	db = d
	reset()
	if e = trimPoints(); e != nil {
		issue = e.Error()
	}
	return nil
}
