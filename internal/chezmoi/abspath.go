package chezmoi

import (
	"cmp"
	"fmt"
	"path"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/go-viper/mapstructure/v2"
)

var (
	DotAbsPath   = NewAbsPath(".")
	EmptyAbsPath = NewAbsPath("")
	RootAbsPath  = NewAbsPath("/")
)

// An AbsPath is a path with forward slashes. It is normally absolute, but this is
// not enforced as some values, for example "-" for stdout and target names in
// archives and dumps, are not absolute paths.
type AbsPath struct {
	absPath string
}

// NewAbsPath returns a new AbsPath with absPath's separators converted to forward
// slashes. It does not check that absPath is absolute. Use NewAbsPathFromExtPath
// or NormalizePath to make a path absolute.
func NewAbsPath(absPath string) AbsPath {
	return AbsPath{
		absPath: filepath.ToSlash(absPath),
	}
}

// Append appends s to p.
func (p AbsPath) Append(s string) AbsPath {
	return NewAbsPath(p.absPath + s)
}

// Base returns p's basename.
func (p AbsPath) Base() string {
	return path.Base(p.absPath)
}

// Bytes returns p as a []byte.
func (p AbsPath) Bytes() []byte {
	return []byte(p.absPath)
}

// Dir returns p's directory.
func (p AbsPath) Dir() AbsPath {
	return NewAbsPath(filepath.Dir(p.absPath))
}

// Ext returns p's extension.
func (p AbsPath) Ext() string {
	return path.Ext(p.absPath)
}

// HasDirPrefix returns if p has the given prefix.
func (p AbsPath) HasDirPrefix(prefix AbsPath) bool {
	return strings.HasPrefix(p.WithTrailingSlash().String(), prefix.WithTrailingSlash().String())
}

// IsEmpty returns if p is empty.
func (p AbsPath) IsEmpty() bool {
	return p.absPath == ""
}

// Join returns a new AbsPath with relPaths appended.
func (p AbsPath) Join(relPaths ...RelPath) AbsPath {
	relPathStrs := make([]string, len(relPaths)+1)
	relPathStrs[0] = p.absPath
	for i, relPath := range relPaths {
		relPathStrs[i+1] = relPath.String()
	}
	return NewAbsPath(filepath.Join(relPathStrs...))
}

// JoinString returns a new AbsPath with ss appended.
func (p AbsPath) JoinString(ss ...string) AbsPath {
	strs := make([]string, len(ss)+1)
	strs[0] = p.absPath
	copy(strs[1:], ss)
	return NewAbsPath(filepath.Join(strs...))
}

// Len returns the length of p.
func (p AbsPath) Len() int {
	return len(p.absPath)
}

// MarshalText implements encoding.TextMarshaler.MarshalText.
func (p AbsPath) MarshalText() ([]byte, error) {
	return []byte(p.absPath), nil
}

// MustTrimDirPrefix is like TrimDirPrefix but panics on any error.
func (p AbsPath) MustTrimDirPrefix(dirPrefix AbsPath) RelPath {
	relPath, err := p.TrimDirPrefix(dirPrefix)
	if err != nil {
		panic(err)
	}
	return relPath
}

// Set implements github.com/spf13/pflag.Value.Set.
func (p *AbsPath) Set(s string) error {
	if s == "" {
		p.absPath = ""
		return nil
	}
	homeDirAbsPath, err := HomeDirAbsPath()
	if err != nil {
		return err
	}
	absPath, err := NewAbsPathFromExtPath(s, homeDirAbsPath)
	if err != nil {
		return err
	}
	*p = absPath
	return nil
}

// Split returns p's directory and file.
func (p AbsPath) Split() (AbsPath, RelPath) {
	dir, file := path.Split(p.String())
	// Keep the trailing slash on root directories, including Windows drive roots
	// as C: is the current directory on drive C, not its root.
	if dir != filepath.VolumeName(dir)+"/" {
		dir = strings.TrimSuffix(dir, "/")
	}
	return NewAbsPath(dir), NewRelPath(file)
}

func (p AbsPath) String() string {
	return p.absPath
}

// TrimDirPrefix trims prefix from p.
func (p AbsPath) TrimDirPrefix(dirPrefixAbsPath AbsPath) (RelPath, error) {
	dirAbsPath := dirPrefixAbsPath.WithTrailingSlash()
	if p.WithTrailingSlash() == dirAbsPath {
		return EmptyRelPath, nil
	}
	if !strings.HasPrefix(p.absPath, dirAbsPath.absPath) {
		return EmptyRelPath, &NotInAbsDirError{
			pathAbsPath: p,
			dirAbsPath:  dirPrefixAbsPath,
		}
	}
	return NewRelPath(p.absPath[len(dirAbsPath.absPath):]), nil
}

// TrimSuffix returns p with the optional suffix removed.
func (p AbsPath) TrimSuffix(suffix string) AbsPath {
	return NewAbsPath(strings.TrimSuffix(p.absPath, suffix))
}

// Type implements github.com/spf13/pflag.Value.Type.
func (p AbsPath) Type() string {
	return "path"
}

// UnmarshalText implements encoding.TextUnmarshaler.UnmarshalText.
func (p *AbsPath) UnmarshalText(data []byte) error {
	*p = NewAbsPath(string(data))
	return nil
}

// WithTrailingSlash returns p with a trailing slash.
func (p AbsPath) WithTrailingSlash() AbsPath {
	if strings.HasSuffix(p.absPath, "/") {
		return p
	}
	return NewAbsPath(p.absPath + "/")
}

func CompareAbsPaths(p1, p2 AbsPath) int {
	return cmp.Compare(p1.absPath, p2.absPath)
}

// HomeDirAbsPath returns the user's home directory as an AbsPath.
func HomeDirAbsPath() (AbsPath, error) {
	userHomeDir, err := UserHomeDir()
	if err != nil {
		return EmptyAbsPath, err
	}
	absPath, err := NormalizePath(userHomeDir)
	if err != nil {
		return EmptyAbsPath, err
	}
	return absPath, nil
}

// StringToAbsPathHookFunc is a
// github.com/go-viper/mapstructure/v2.DecodeHookFunc that parses an AbsPath
// from a string.
func StringToAbsPathHookFunc() mapstructure.DecodeHookFunc {
	return func(from, to reflect.Type, data any) (any, error) {
		if to != reflect.TypeFor[AbsPath]() {
			return data, nil
		}
		s, ok := data.(string)
		if !ok {
			return nil, fmt.Errorf("expected a string, got a %T", data)
		}
		var absPath AbsPath
		if err := absPath.Set(s); err != nil {
			return nil, err
		}
		return absPath, nil
	}
}
