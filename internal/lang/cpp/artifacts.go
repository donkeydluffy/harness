package cpp

// BuildDirs 返回 C/C++ 生态的构建缓存目录名（IF-065）。
func (Lang) BuildDirs() []string {
	return []string{"build", "cmake-build-debug", "cmake-build-release"}
}

// Lockfiles 返回 C/C++ 生态的依赖锁文件名（IF-065）。
func (Lang) Lockfiles() []string { return []string{"conan.lock"} }
