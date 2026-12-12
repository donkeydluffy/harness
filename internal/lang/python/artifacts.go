package python

// BuildDirs 返回 Python 生态的构建与依赖缓存目录名（IF-065）。
func (Lang) BuildDirs() []string {
	return []string{"__pycache__", ".venv", "venv", ".pytest_cache", ".mypy_cache", "dist", "build"}
}

// Lockfiles 返回 Python 生态的依赖锁文件名（IF-065）。
func (Lang) Lockfiles() []string { return []string{"poetry.lock", "uv.lock", "Pipfile.lock"} }
