package files

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"
)

func ScanArchive(base string, link Link) {
	archive := &Archive{Base: base}

	link.Started()

	defer func() {
		link.Send(FilesScanned{Base: base, Scanned: len(archive.Files)})
		link.Send(archive)
		link.Finished()
	}()

	dirFs := os.DirFS(base)
	err := fs.WalkDir(dirFs, ".", func(path string, d fs.DirEntry, err error) error {
		time.Sleep(2 * time.Millisecond) // TODO remove
		if err != nil {
			return err
		}
		if link.ShoudStop() {
			return fs.SkipAll
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), "~~~") {
				return fs.SkipDir
			}

			id := ""
			meta := getMeta(path)
			record := strings.Split(meta, ",")
			if len(record) == folderMetaFields {
				version := record[0]
				if version == folderMetaVersion {
					id = record[1]
				}
			}

			archive.Folders = append(archive.Folders, Folder{Path: path, Id: id})

		} else if d.Type().IsRegular() {
			if d.Name() == ".DS_Store" || strings.HasPrefix(d.Name(), "._") {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}

			size := info.Size()
			if size == 0 {
				return nil
			}

			modTime := info.ModTime()
			modTime = modTime.UTC().Round(time.Second)

			hash, err := hashFile(filepath.Join(base, path), info)
			if err != nil {
				return err
			}
			archive.Files = append(archive.Files, File{
				Path:    norm.NFC.String(path),
				Size:    size,
				ModTime: modTime,
				Hash:    hash,
			})
			if len(archive.Files)%100 == 0 {
				link.Send(FilesScanned{Base: base, Scanned: len(archive.Files)})
			}
		}
		return nil
	})
	if err != nil {
		link.Send(Error{Base: base, Err: err})
	}
}

const folderMetaFields = 2
const folderMetaVersion = "v1"
const fileMetaFields = 4
const fileMetaVersion = "v1"

func hashFile(path string, info fs.FileInfo) (string, error) {
	meta := getMeta(path)
	record := strings.Split(meta, ",")
	if len(record) == fileMetaFields {
		version := record[0]
		size, _ := strconv.ParseInt(record[1], 10, 64)
		modTime, _ := time.Parse(time.RFC3339, record[2])
		modTime = modTime.UTC().Round(time.Second)
		hash := record[3]
		if version == fileMetaVersion && size == info.Size() && modTime.Equal(info.ModTime().UTC().Round(time.Second)) && hash != "" {
			return hash, nil
		}
	}

	hash := sha256.New()
	hash.Write([]byte(fileMetaVersion))

	buf := make([]byte, bufSize)
	binary.LittleEndian.PutUint64(buf, uint64(info.Size()))
	hash.Write(buf[:8])

	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	offset := bufSize
	if info.Size() > 2*bufSize {
		offset = info.Size() - bufSize
	}
	nr, er := file.Read(buf)
	if er != nil && er != io.EOF {
		return "", err
	}
	hash.Write(buf[:nr])
	if info.Size() > bufSize {
		nr, er := file.ReadAt(buf, offset)
		if er != nil && er != io.EOF {
			return "", er
		}
		hash.Write(buf[:nr])
	}
	strHash := base64.RawURLEncoding.EncodeToString(hash.Sum(nil))
	setFileHash(path, info.Size(), info.ModTime(), strHash)
	return strHash, nil
}

func setFileHash(path string, size int64, modTime time.Time, hash string) {
	meta := fmt.Sprintf("%s,%d,%s,%s", fileMetaVersion, size, modTime.UTC().Round(time.Second).Format(time.RFC3339), hash)
	setMeta(path, meta)
}
