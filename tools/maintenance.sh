#!/usr/bin/env bash
# Run in a local clone with GitHub CLI credentials.
set -euo pipefail
repo=aproof-git/TrofeoStudio
line=maintenance/1.8
cd "$(git rev-parse --show-toplevel)"
[[ $(git remote get-url origin) == "https://github.com/$repo.git" && $(git remote get-url --push origin) == "https://github.com/$repo.git" ]] || exit 1
git fetch --prune origin
case ${1:-} in
 hotfix|fix|feature)
  [[ $2 =~ ^[a-z0-9][a-z0-9.-]*$ ]]
  git worktree add --no-track -b "$1/1.8-$2" "../TrofeoStudio-$1-$2" "origin/$line"
  ;;
 integrate|port)
  [[ $2 =~ ^[0-9]+$ ]]
  info(){ gh pr view "$1" -R "$repo" --json baseRefName,state,headRefOid,mergeCommit --jq '[.baseRefName,.state,.headRefOid,(.mergeCommit.oid//"-")]|join(" ")'; }
  read -r target status head merge <<<"$(info "$2")"
  [[ $target == "$line" ]]
  if [[ $1 == integrate && $status == OPEN ]];then
   gh pr checks "$2" -R "$repo" --required --watch
   gh pr merge "$2" -R "$repo" --merge --match-head-commit "$head"
   read -r target status head merge <<<"$(info "$2")"
  fi
  [[ $status == MERGED && $target == "$line" ]]
  git fetch origin
  git merge-base --is-ancestor "$merge" "origin/$line"
  [[ $(git rev-parse "$merge^2") == "$head" ]]
  name="port/1.8-pr-$2"
  if [[ -n $(gh pr list -R "$repo" --head "$name" --base develop --state all --json number --jq '.[0].number // empty') ]];then echo "Port exists: $name";exit 0;fi
  path="$(dirname "$PWD")/TrofeoStudio-port-$2"
  git worktree add --no-track -b "$name" "$path" origin/develop
  if ! git -C "$path" cherry-pick -x -m 1 "$merge";then echo "Review conflict in $path";exit 1;fi
  git -C "$path" push -u origin "$name"
  gh pr create -R "$repo" --head "$name" --base develop --title "Port #$2 to develop" --body "1.8.x → develop · #$2"
  git worktree remove "$path"
  ;;
 *) echo 'hotfix NAME | fix NAME | feature NAME | integrate PR | port PR';exit 1;;
esac
