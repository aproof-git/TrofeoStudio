//go:build linux && cgo

package main

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdint.h>
#include <string.h>

// NVML public ABI. All optional queries distinguish a missing value from zero.
typedef void *gpu;
typedef struct { char legacy[16]; unsigned attrs[5]; char bus[32]; } pci_v3;
typedef struct { unsigned version, fan, speed; } rpm_v1;
typedef struct { unsigned long long total, free, used; } mem_v1;
typedef struct { unsigned gpu_load, memory; } utilization;
typedef struct { char bus[32]; double value[10]; } sample;
static int sample_nvml(sample *out, unsigned cap) {
    void *lib = dlopen("libnvidia-ml.so.1", RTLD_NOW|RTLD_LOCAL);
    if (!lib) return 0;
    #define GET(name, args) int (*name) args = dlsym(lib, "nvml" #name)
    GET(Init_v2,(void)); GET(Shutdown,(void));
    GET(DeviceGetCount_v2,(unsigned*));
    GET(DeviceGetHandleByIndex_v2,(unsigned,gpu*));
    GET(DeviceGetPciInfo_v3,(gpu,pci_v3*));
    GET(DeviceGetTemperature,(gpu,unsigned,unsigned*));
    GET(DeviceGetPowerUsage,(gpu,unsigned*));
    GET(DeviceGetClockInfo,(gpu,unsigned,unsigned*));
    GET(DeviceGetUtilizationRates,(gpu,utilization*));
    GET(DeviceGetMemoryInfo,(gpu,mem_v1*));
    GET(DeviceGetNumFans,(gpu,unsigned*));
    GET(DeviceGetFanSpeedRPM,(gpu,rpm_v1*));
    GET(DeviceGetFanSpeed_v2,(gpu,unsigned,unsigned*));
    #undef GET
    unsigned n=0, count=0;
    if (!Init_v2 || !Shutdown || !DeviceGetCount_v2 || !DeviceGetHandleByIndex_v2 ||
        !DeviceGetPciInfo_v3 || Init_v2()) goto done;
    if (DeviceGetCount_v2(&n)) n=0;
    for (unsigned i=0; i<n && i<cap; i++) {
        gpu g; pci_v3 pci={0};
        if (DeviceGetHandleByIndex_v2(i,&g) || DeviceGetPciInfo_v3(g,&pci) || !pci.bus[0]) continue;
        sample *s=&out[count++];
        memcpy(s->bus,pci.bus,31);
        double *v=s->value;
        for (int j=0;j<10;j++) v[j]=-1;
        unsigned x=0,fans=0;
        utilization u; mem_v1 mem;
        if (DeviceGetTemperature && !DeviceGetTemperature(g,0,&x)) v[0]=x;
        if (DeviceGetPowerUsage && !DeviceGetPowerUsage(g,&x)) v[1]=x/1000.;
        if (DeviceGetClockInfo && !DeviceGetClockInfo(g,0,&x)) v[2]=x;
        if (DeviceGetUtilizationRates && !DeviceGetUtilizationRates(g,&u)) v[3]=u.gpu_load;
        if (DeviceGetMemoryInfo && !DeviceGetMemoryInfo(g,&mem) && mem.total && mem.used<=mem.total) {
            v[4]=mem.used/1048576.; v[5]=mem.total/1048576.;
        }
        if (DeviceGetNumFans && !DeviceGetNumFans(g,&fans)) {
            for (unsigned j=0;j<fans && j<2;j++) {
                rpm_v1 f={sizeof(rpm_v1)|(1u<<24),j,0};
                if (DeviceGetFanSpeedRPM && !DeviceGetFanSpeedRPM(g,&f)) v[6+j]=f.speed;
                if (DeviceGetFanSpeed_v2 && !DeviceGetFanSpeed_v2(g,j,&x)) v[8+j]=x;
            }
        }
    }
    Shutdown();
done:
    dlclose(lib);
    return count;
}
*/
import "C"

func init() {
	nvRead = func() []device {
		var samples [16]C.sample
		var result []device
		n := int(C.sample_nvml(&samples[0], 16))
		for i := 0; i < n; i++ {
			var data []float64
			for _, v := range samples[i].value {
				data = append(data, float64(v))
			}
			d := gpuSample(C.GoString(&samples[i].bus[0]), data)
			if len(d.Children) > 0 {
				result = append(result, d)
			}
		}
		return result
	}
}
