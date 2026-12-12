package java

// BuildDirs 返回 Java/Kotlin 生态的构建缓存目录名（IF-065）。
func (Lang) BuildDirs() []string { return []string{"target", "build", ".gradle"} }

// Lockfiles 返回 Java/Kotlin 生态的依赖锁文件名（IF-065）。
func (Lang) Lockfiles() []string { return []string{"gradle.lockfile"} }
