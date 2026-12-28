package toolrun

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var kernelJob = syscall.NewLazyDLL("kernel32.dll")

func jobName(id string) (*uint16, error) {
	if id == "" || strings.ContainsAny(id, "\\/") {
		return nil, fmt.Errorf("无效的运行编号")
	}
	return syscall.UTF16PtrFromString(`Global\Harness.Integration.` + id)
}

// 只查询本轮专用作业。访问被拒绝、未知错误和仍有活动成员都不允许交接。
func previousExited(id string, _ int) bool {
	name, e := jobName(id)
	if e != nil {
		return false
	}
	const query = 4
	h, _, e := kernelJob.NewProc("OpenJobObjectW").Call(query, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return e == syscall.ERROR_FILE_NOT_FOUND
	}
	job := syscall.Handle(h)
	defer syscall.CloseHandle(job)
	empty, e := jobEmpty(job)
	return e == nil && empty
}

// 只使用非继承的控制句柄。关闭最后一个句柄时回收本作业及嵌套作业。
func createRunJob(id string) (syscall.Handle, error) {
	name, e := jobName(id)
	if e != nil {
		return 0, e
	}
	h, _, e := kernelJob.NewProc("CreateJobObjectW").Call(0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return 0, e
	}
	job := syscall.Handle(h)
	if e == syscall.ERROR_ALREADY_EXISTS {
		syscall.CloseHandle(job)
		return 0, e
	}
	// JOBOBJECT_EXTENDED_LIMIT_INFORMATION，LimitFlags 在两个 LARGE_INTEGER 后。
	var limits [18]uint64
	size := uintptr(144)
	if unsafe.Sizeof(h) == 4 {
		size = 112
	}
	limits[2] = 0x2000 // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	ok, _, e := kernelJob.NewProc("SetInformationJobObject").Call(h, 9, uintptr(unsafe.Pointer(&limits[0])), size)
	if ok == 0 {
		syscall.CloseHandle(job)
		return 0, e
	}
	return job, nil
}

// STARTUPINFOEX 的作业列表由系统在创建时关联，避免先启动再登记的时间窗口。
func startInJob(c *exec.Cmd, job syscall.Handle) (syscall.ProcessInformation, error) {
	var pi syscall.ProcessInformation
	if c.Err != nil {
		return pi, c.Err
	}
	app, e := syscall.UTF16PtrFromString(c.Path)
	if e != nil {
		return pi, e
	}
	cwd, e := syscall.UTF16PtrFromString(c.Dir)
	if e != nil {
		return pi, e
	}
	args := make([]string, len(c.Args))
	for i, arg := range c.Args {
		args[i] = syscall.EscapeArg(arg)
	}
	if len(args) == 3 && c.Args[1] == "/C" {
		// cmd.exe 以整段命令解释 /C 的余下内容，保留内部引号和重定向。
		args[2] = `"` + c.Args[2] + `"`
	}
	line, e := syscall.UTF16PtrFromString(strings.Join(args, " "))
	if e != nil {
		return pi, e
	}
	initList := kernelJob.NewProc("InitializeProcThreadAttributeList")
	var size uintptr
	_, _, e = initList.Call(0, 1, 0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		return pi, e
	}
	buf := make([]uintptr, (size+unsafe.Sizeof(size)-1)/unsafe.Sizeof(size))
	var si struct {
		syscall.StartupInfo
		attrs *uintptr
	}
	si.Cb = uint32(unsafe.Sizeof(si))
	si.attrs = &buf[0]
	ok, _, e := initList.Call(uintptr(unsafe.Pointer(si.attrs)), 1, 0, uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return pi, e
	}
	// 属性列表保存句柄地址，删除属性列表之前保持两段内存有效。
	var pins runtime.Pinner
	pins.Pin(&job)
	pins.Pin(si.attrs)
	defer pins.Unpin()
	defer func() { kernelJob.NewProc("DeleteProcThreadAttributeList").Call(uintptr(unsafe.Pointer(si.attrs))) }()
	const jobList = 0x2000d
	ok, _, e = kernelJob.NewProc("UpdateProcThreadAttribute").Call(uintptr(unsafe.Pointer(si.attrs)), 0, jobList, uintptr(unsafe.Pointer(&job)), unsafe.Sizeof(job), 0, 0)
	if ok == 0 {
		return pi, e
	}
	const extendedStartupInfoPresent = 0x80000
	e = syscall.CreateProcess(app, line, nil, nil, false, extendedStartupInfoPresent, nil, cwd, &si.StartupInfo, &pi)
	return pi, e
}

func jobEmpty(job syscall.Handle) (bool, error) {
	var info struct {
		Times                             [4]int64
		Faults, Total, Active, Terminated uint32
	}
	ok, _, e := kernelJob.NewProc("QueryInformationJobObject").Call(uintptr(job), 1, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), 0)
	if ok == 0 {
		return false, e
	}
	return info.Active == 0, nil
}

func runGroup(c *exec.Cmd, id string, started func(int) error) (int, bool, error) {
	var (
		job syscall.Handle
		pi  syscall.ProcessInformation
	)
	return runManagedTree(treeOps{
		associate: func() (int, func(), error) {
			var e error
			job, e = createRunJob(id)
			if e != nil {
				return 0, nil, fmt.Errorf("无法创建隔离作业：%w", e)
			}
			pi, e = startInJob(c, job)
			if e != nil {
				syscall.CloseHandle(job)
				return 0, nil, fmt.Errorf("无法将测试加入隔离作业：%w", e)
			}
			syscall.CloseHandle(pi.Thread)
			return int(pi.ProcessId), func() {
				syscall.CloseHandle(pi.Process)
				syscall.CloseHandle(job)
			}, nil
		},
		wait: func() (int, error) {
			if state, e := syscall.WaitForSingleObject(pi.Process, syscall.INFINITE); e != nil || state != syscall.WAIT_OBJECT_0 {
				return -1, fmt.Errorf("等待测试进程失败 (%d)：%v", state, e)
			}
			var code uint32
			if e := syscall.GetExitCodeProcess(pi.Process, &code); e != nil {
				return -1, e
			}
			return int(code), nil
		},
		query: func() (bool, error) {
			return jobEmpty(job)
		},
		poll: func() {
			time.Sleep(25 * time.Millisecond)
		},
	}, started)
}
