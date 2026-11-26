package thumbnail

import (
	"catears/ffs/lib/assert"
	"catears/ffs/lib/autofolder"
	"testing"
)

type testableAutofolder struct {
	Subs []string
}

func newTestableAutofolder() *testableAutofolder {
	return &testableAutofolder{
		Subs: []string{},
	}
}

func (*testableAutofolder) Get() (string, error) {
	return "", nil
}

func (t *testableAutofolder) Sub(s string) autofolder.AutoFolder {
	t.Subs = append(t.Subs, s)
	return t
}

func (*testableAutofolder) Recreate() error {
	return nil
}

func (*testableAutofolder) Peek() string {
	return ""
}

func TestReplaceThumbnailName(t *testing.T) {
	assert.Equal(t, AsThumbnailName("/tmp/my_file.mp3"), "af40ff523b64c7d8015ef9c4bc6ee627eda10481e97eeb0d5d47f3b0bf1f56d2.webp")
}

func TestEmptyString(t *testing.T) {
	assert.Equal(t, AsThumbnailName(""), "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855.webp")
}

func TestPathWithoutExtension(t *testing.T) {
	assert.Equal(t, AsThumbnailName("/tmp/dir_or_no_dir"), "4faba8e7cae28daaed436fb5311ca1d8813c20f066543ed581a96bfd6bfe8fff.webp")
}

func TestDifferingButSimilarPathsDoNotCollide(t *testing.T) {
	assert.NotEqual(t, AsThumbnailName("/tmp/a_b_c"), AsThumbnailName("/tmp/a/b/c"))
}

func getSubFolder(filePath string) *testableAutofolder {
	af := newTestableAutofolder()
	ResolveThumbnailFolder(af, "default-disk", filePath)
	return af
}

func TestResolveThumbnailFolder(t *testing.T) {
	af := getSubFolder("/tmp/my_file.mp3")
	assert.Equal(t, len(af.Subs), 3)
	assert.Equal(t, af.Subs[0], "default-disk")
	assert.Equal(t, af.Subs[1], "af4")
	assert.Equal(t, af.Subs[2], "0ff")
}

func TestResolveThumbnailFolderWithTooShortNameRepeatsLastNonExtensionCharacter(t *testing.T) {
	af := getSubFolder("/tmp/my.jpg")
	assert.Equal(t, len(af.Subs), 3)
	assert.Equal(t, af.Subs[0], "default-disk")
	assert.Equal(t, af.Subs[1], "3dd")
	assert.Equal(t, af.Subs[2], "566")
}

func TestResolveThumbnailFolderWithNoExtension(t *testing.T) {
	af := getSubFolder("/tmp/no_ext")
	assert.Equal(t, len(af.Subs), 3)
	assert.Equal(t, af.Subs[0], "default-disk")
	assert.Equal(t, af.Subs[1], "441")
	assert.Equal(t, af.Subs[2], "cfc")
}

func TestResolveThumbnailFolderWithDotfile(t *testing.T) {
	// Dotfiles are special cases where the dot is not indicative of a file extension, but we instead discard the initial dot
	af := getSubFolder(".bashrc")
	assert.Equal(t, len(af.Subs), 3)
	assert.Equal(t, af.Subs[0], "default-disk")
	assert.Equal(t, af.Subs[1], "b7c")
	assert.Equal(t, af.Subs[2], "f3e")
}
