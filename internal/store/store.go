// Package store implements the on-disk knowledge base: a plain directory of
// Markdown files plus one tbase.json holding workspace settings, icons and
// ordering. In encrypted mode note bodies are sealed with AES-256-GCM.
package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/scrypt"
)

const (
	metaFile       = "tbase.json"
	docsDir        = "files"
	plainNoteExt   = ".md"
	secureNoteExt  = ".mdenc"
	linkExt        = ".link"
	docExt         = ".doc"
	encMagic       = "TBM1"
	verifyLabel    = "tbase.verify.v1"
	assetsDir      = "assets"
	defaultWelcome = "welcome"
)

// Kind distinguishes the three node types.
type Kind int

const (
	KindFolder Kind = iota
	KindNote
	KindLink
	KindDoc
)

func (k Kind) String() string {
	switch k {
	case KindFolder:
		return "folder"
	case KindNote:
		return "note"
	default:
		return "link"
	}
}

// Node is one entry of the tree.
type Node struct {
	Name     string
	Rel      string // path relative to the workspace root, "/" separated
	Kind     Kind
	Icon     string
	Target   string // link target (url or local path)
	LinkKind string // "url" | "file" | "folder"
	DocKind  string // file extension of a document node, without the dot
	Children []*Node
}

// Link is the payload stored in a .link file.
type Link struct {
	Kind   string `json:"kind"`   // url | file | folder
	Target string `json:"target"` // url or absolute path
	Note   string `json:"note,omitempty"`
}

// Meta is the content of tbase.json.
type Meta struct {
	Version   int                 `json:"version"`
	Name      string              `json:"name"`
	Salt      string              `json:"salt"`
	Verify    string              `json:"verify"`
	Encrypted bool                `json:"encrypted"`
	Created   string              `json:"created"`
	Icons     map[string]string   `json:"icons,omitempty"`
	Order     map[string][]string `json:"order,omitempty"`
	Tags      map[string][]string `json:"tags,omitempty"`
}

// Workspace is an open knowledge base.
type Workspace struct {
	Root string
	Meta Meta
	Tree *Node

	key []byte

	// link index, rebuilt lazily and invalidated by edits
	fwd       map[string][]LinkTarget
	back      map[string][]linkRef
	linkDirty bool
}

// Create initialises a new workspace in root.
func Create(root, name, password string, encrypted bool) (*Workspace, error) {
	if strings.TrimSpace(password) == "" {
		return nil, errors.New("密码不能为空")
	}
	root = filepath.Clean(root)
	if entries, err := os.ReadDir(root); err == nil && len(entries) > 0 {
		return nil, errors.New("目录不是空的，请选择一个空目录")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("无法创建目录: %w", err)
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key := deriveKey(password, salt)
	w := &Workspace{
		Root: root,
		Meta: Meta{
			Version:   1,
			Name:      name,
			Salt:      base64.StdEncoding.EncodeToString(salt),
			Verify:    verifyValue(key),
			Encrypted: encrypted,
			Created:   time.Now().Format("2006-01-02 15:04:05"),
			Icons:     map[string]string{},
			Order:     map[string][]string{},
			Tags:      map[string][]string{},
		},
		key: key,
	}
	if err := w.saveMeta(); err != nil {
		return nil, err
	}
	if _, err := w.CreateNote("", "欢迎使用 tbase"); err != nil {
		return nil, err
	}
	if err := w.Reload(); err != nil {
		return nil, err
	}
	if n := w.findByRel(w.welcomeRel()); n != nil {
		_ = w.WriteNote(n.Rel, welcomeText(name))
	}
	return w, nil
}

// Open loads the workspace stored in root without unlocking it.
func Open(root string) (*Workspace, error) {
	root = filepath.Clean(root)
	data, err := os.ReadFile(filepath.Join(root, metaFile))
	if err != nil {
		return nil, errors.New("这里不是一个 tbase 知识库（缺少 tbase.json）")
	}
	w := &Workspace{Root: root}
	if err := json.Unmarshal(data, &w.Meta); err != nil {
		return nil, fmt.Errorf("tbase.json 损坏: %w", err)
	}
	if w.Meta.Icons == nil {
		w.Meta.Icons = map[string]string{}
	}
	if w.Meta.Order == nil {
		w.Meta.Order = map[string][]string{}
	}
	if w.Meta.Tags == nil {
		w.Meta.Tags = map[string][]string{}
	}
	return w, nil
}

// Unlock checks the password and derives the workspace key.
func (w *Workspace) Unlock(password string) error {
	salt, err := base64.StdEncoding.DecodeString(w.Meta.Salt)
	if err != nil {
		return errors.New("tbase.json 中的 salt 无效")
	}
	key := deriveKey(password, salt)
	if subtle.ConstantTimeCompare([]byte(verifyValue(key)), []byte(w.Meta.Verify)) != 1 {
		return errors.New("密码不正确")
	}
	w.key = key
	return w.Reload()
}

// Unlocked reports whether the workspace key is available.
func (w *Workspace) Unlocked() bool { return len(w.key) == 32 }

// Reload rescans the directory tree from disk.
func (w *Workspace) Reload() error {
	root := w.scan("")
	w.Tree = root
	w.markLinksDirty()
	return nil
}

func (w *Workspace) scan(relDir string) *Node {
	n := &Node{Name: w.displayName(relDir), Rel: relDir, Kind: KindFolder}
	if relDir != "" {
		n.Icon = w.Meta.Icons[relDir]
	}
	entries, err := os.ReadDir(w.abs(relDir))
	if err != nil {
		return n
	}
	for _, e := range entries {
		name := e.Name()
		if relDir == "" && name == metaFile {
			continue
		}
		if strings.HasPrefix(name, ".") {
			continue
		}
		if e.IsDir() {
			if relDir == "" && (name == assetsDir || name == docsDir) {
				continue
			}
			child := w.scan(pathJoin(relDir, name))
			n.Children = append(n.Children, child)
			continue
		}
		lower := strings.ToLower(name)
		switch {
		case strings.HasSuffix(lower, secureNoteExt), strings.HasSuffix(lower, plainNoteExt),
			strings.HasSuffix(lower, ".markdown"), strings.HasSuffix(lower, ".txt"):
			rel := pathJoin(relDir, name)
			n.Children = append(n.Children, &Node{
				Name: trimExt(name), Rel: rel, Kind: KindNote, Icon: w.Meta.Icons[rel],
			})
		case strings.HasSuffix(lower, linkExt):
			rel := pathJoin(relDir, name)
			n.Children = append(n.Children, &Node{
				Name: trimExt(name), Rel: rel, Kind: KindLink, Icon: w.Meta.Icons[rel],
			})
		case strings.HasSuffix(lower, docExt):
			rel := pathJoin(relDir, name)
			kind := ""
			if d, err := w.ReadDoc(rel); err == nil {
				kind = strings.ToLower(strings.TrimPrefix(filepath.Ext(d.Name), "."))
			}
			n.Children = append(n.Children, &Node{
				Name: trimExt(name), Rel: rel, Kind: KindDoc, Icon: w.Meta.Icons[rel], DocKind: kind,
			})
		}
	}
	w.sortChildren(relDir, n.Children)
	return n
}

func (w *Workspace) sortChildren(relDir string, kids []*Node) {
	order := w.Meta.Order[relDir]
	rank := make(map[string]int, len(order))
	for i, n := range order {
		rank[strings.ToLower(n)] = i
	}
	sort.SliceStable(kids, func(i, j int) bool {
		ri, iok := rank[strings.ToLower(baseName(kids[i].Rel))]
		rj, jok := rank[strings.ToLower(baseName(kids[j].Rel))]
		if iok != jok {
			return iok
		}
		if iok && ri != rj {
			return ri < rj
		}
		if (kids[i].Kind == KindFolder) != (kids[j].Kind == KindFolder) {
			return kids[i].Kind == KindFolder
		}
		return strings.ToLower(kids[i].Name) < strings.ToLower(kids[j].Name)
	})
}

// Find returns the node with the given relative path.
func (w *Workspace) Find(rel string) *Node {
	return findByRel(w.Tree, rel)
}

func findByRel(n *Node, rel string) *Node {
	if n == nil {
		return nil
	}
	if n.Rel == rel {
		return n
	}
	for _, c := range n.Children {
		if found := findByRel(c, rel); found != nil {
			return found
		}
	}
	return nil
}

func (w *Workspace) findByRel(rel string) *Node { return findByRel(w.Tree, rel) }

// ParentRel returns the parent's relative path.
func ParentRel(rel string) string {
	i := strings.LastIndex(rel, "/")
	if i < 0 {
		return ""
	}
	return rel[:i]
}

// ReadNote returns the markdown source of a note.
func (w *Workspace) ReadNote(rel string) (string, error) {
	raw, err := os.ReadFile(w.abs(rel))
	if err != nil {
		return "", err
	}
	if strings.HasSuffix(strings.ToLower(rel), secureNoteExt) {
		raw, err = w.decrypt(raw)
		if err != nil {
			return "", err
		}
	}
	s := string(raw)
	if strings.HasPrefix(s, "\ufeff") {
		s = s[3:]
	}
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	return s, nil
}

// WriteNote stores markdown source for a note.
func (w *Workspace) WriteNote(rel, text string) error {
	data := []byte(strings.ReplaceAll(text, "\r\n", "\n"))
	var err error
	if strings.HasSuffix(strings.ToLower(rel), secureNoteExt) {
		data, err = w.encrypt(data)
		if err != nil {
			return err
		}
	}
	w.markLinksDirty()
	return os.WriteFile(w.abs(rel), data, 0o644)
}

// ReadLink loads a link node payload.
func (w *Workspace) ReadLink(rel string) (Link, error) {
	var l Link
	raw, err := os.ReadFile(w.abs(rel))
	if err != nil {
		return l, err
	}
	if w.Meta.Encrypted && len(w.key) == 32 {
		if raw, err = w.decrypt(raw); err != nil {
			return l, err
		}
	}
	err = json.Unmarshal(raw, &l)
	return l, err
}

// WriteLink stores a link node payload.
func (w *Workspace) WriteLink(rel string, l Link) error {
	raw, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	if w.Meta.Encrypted && len(w.key) == 32 {
		if raw, err = w.encrypt(raw); err != nil {
			return err
		}
	}
	return os.WriteFile(w.abs(rel), raw, 0o644)
}

// DocFile is the payload stored in a .doc file.
type DocFile struct {
	Name string `json:"name"` // original file name, extension included
	Kind string `json:"kind"` // copied | external
	Path string `json:"path"` // workspace relative when copied, absolute when external
}

// CreateDoc attaches a document (Word, Excel, PowerPoint, PDF, image...) to the
// knowledge base, either by copying it in or by referencing it in place.
func (w *Workspace) CreateDoc(parentRel, name, srcPath string, copyIn bool) (string, error) {
	st, err := os.Stat(srcPath)
	if err != nil || st.IsDir() {
		return "", errors.New("请选择一个存在的文件")
	}
	base := filepath.Base(srcPath)
	d := DocFile{Name: base}
	if copyIn {
		if err := os.MkdirAll(w.abs(docsDir), 0o755); err != nil {
			return "", err
		}
		ext := filepath.Ext(base)
		stem := strings.TrimSuffix(base, ext)
		target := pathJoin(docsDir, w.uniqueName(docsDir, sanitizeName(stem), ext))
		data, err := os.ReadFile(srcPath)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(w.abs(target), data, 0o644); err != nil {
			return "", err
		}
		d.Kind = "copied"
		d.Path = target
	} else {
		d.Kind = "external"
		d.Path = srcPath
	}
	if strings.TrimSpace(name) == "" {
		name = trimExt(base)
	}
	rel := pathJoin(parentRel, w.uniqueName(parentRel, sanitizeName(name), docExt))
	if err := w.WriteDoc(rel, d); err != nil {
		return "", err
	}
	return rel, w.Reload()
}

// ReadDoc loads a document node payload.
func (w *Workspace) ReadDoc(rel string) (DocFile, error) {
	var d DocFile
	raw, err := os.ReadFile(w.abs(rel))
	if err != nil {
		return d, err
	}
	if w.Meta.Encrypted && len(w.key) == 32 {
		if raw, err = w.decrypt(raw); err != nil {
			return d, err
		}
	}
	err = json.Unmarshal(raw, &d)
	return d, err
}

// WriteDoc stores a document node payload.
func (w *Workspace) WriteDoc(rel string, d DocFile) error {
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if w.Meta.Encrypted && len(w.key) == 32 {
		if raw, err = w.encrypt(raw); err != nil {
			return err
		}
	}
	return os.WriteFile(w.abs(rel), raw, 0o644)
}

// DocPath returns the absolute path of a document node's file.
func (w *Workspace) DocPath(d DocFile) string {
	if d.Kind == "external" {
		return d.Path
	}
	return filepath.Join(w.Root, filepath.FromSlash(d.Path))
}

// CreateFolder makes a new folder under parentRel.
func (w *Workspace) CreateFolder(parentRel, name string) (string, error) {
	name = sanitizeName(name)
	if name == "" {
		return "", errors.New("名称不能为空")
	}
	rel := pathJoin(parentRel, w.uniqueName(parentRel, name, ""))
	if err := os.MkdirAll(w.abs(rel), 0o755); err != nil {
		return "", err
	}
	return rel, w.Reload()
}

// CreateNote makes a new note under parentRel.
func (w *Workspace) CreateNote(parentRel, name string) (string, error) {
	name = sanitizeName(name)
	if name == "" {
		return "", errors.New("名称不能为空")
	}
	ext := w.noteExt()
	rel := pathJoin(parentRel, w.uniqueName(parentRel, name, ext))
	if err := os.WriteFile(w.abs(rel), []byte(""), 0o644); err != nil {
		return "", err
	}
	return rel, w.Reload()
}

// CreateLink makes a new link node under parentRel.
func (w *Workspace) CreateLink(parentRel, name string, l Link) (string, error) {
	name = sanitizeName(name)
	if name == "" {
		name = linkDefaultName(l)
	}
	rel := pathJoin(parentRel, w.uniqueName(parentRel, name, linkExt))
	if err := w.WriteLink(rel, l); err != nil {
		return "", err
	}
	return rel, w.Reload()
}

// Rename renames a node, keeping its extension.
func (w *Workspace) Rename(rel, newName string) (string, error) {
	newName = sanitizeName(newName)
	if newName == "" {
		return "", errors.New("名称不能为空")
	}
	ext := filepath.Ext(rel)
	target := pathJoin(ParentRel(rel), newName+ext)
	if target == rel {
		return rel, nil
	}
	if _, err := os.Stat(w.abs(target)); err == nil {
		return "", errors.New("同名节点已存在")
	}
	if err := os.Rename(w.abs(rel), w.abs(target)); err != nil {
		return "", err
	}
	w.remapMeta(rel, target)
	if err := w.saveMeta(); err != nil {
		return "", err
	}
	return target, w.Reload()
}

// Delete removes a node and everything below it.
func (w *Workspace) Delete(rel string) error {
	if err := os.RemoveAll(w.abs(rel)); err != nil {
		return err
	}
	w.remapMeta(rel, "")
	if err := w.saveMeta(); err != nil {
		return err
	}
	return w.Reload()
}

// Move reparents a node inside the tree.
func (w *Workspace) Move(rel, newParentRel string) (string, error) {
	if newParentRel == rel || strings.HasPrefix(newParentRel, rel+"/") {
		return "", errors.New("不能移动到自身或子节点中")
	}
	target := pathJoin(newParentRel, baseName(rel))
	if target == rel {
		return rel, nil
	}
	if _, err := os.Stat(w.abs(target)); err == nil {
		target = pathJoin(newParentRel, w.uniqueName(newParentRel, trimExt(baseName(rel)), filepath.Ext(rel)))
	}
	if err := os.Rename(w.abs(rel), w.abs(target)); err != nil {
		return "", err
	}
	w.remapMeta(rel, target)
	if err := w.saveMeta(); err != nil {
		return "", err
	}
	return target, w.Reload()
}

// SetIcon stores a custom icon reference for a node.
func (w *Workspace) SetIcon(rel, icon string) error {
	if w.Meta.Icons == nil {
		w.Meta.Icons = map[string]string{}
	}
	if icon == "" {
		delete(w.Meta.Icons, rel)
	} else {
		w.Meta.Icons[rel] = icon
	}
	return w.saveMeta()
}

// SetOrder persists the child order of a folder.
func (w *Workspace) SetOrder(parentRel string, names []string) error {
	if w.Meta.Order == nil {
		w.Meta.Order = map[string][]string{}
	}
	w.Meta.Order[parentRel] = names
	return w.saveMeta()
}

// RenameWorkspace changes the display name of the knowledge base.
func (w *Workspace) RenameWorkspace(name string) error {
	w.Meta.Name = name
	return w.saveMeta()
}

func (w *Workspace) saveMeta() error {
	data, err := json.MarshalIndent(w.Meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(w.Root, metaFile), data, 0o644)
}

// remapMeta rewrites icon/order keys after a rename or move. A newRel of ""
// deletes the keys instead.
func (w *Workspace) remapMeta(oldRel, newRel string) {
	remap := func(key string) (string, bool) {
		if key == oldRel {
			if newRel == "" {
				return "", false
			}
			return newRel, true
		}
		if strings.HasPrefix(key, oldRel+"/") {
			if newRel == "" {
				return "", false
			}
			return newRel + key[len(oldRel):], true
		}
		return key, true
	}
	icons := map[string]string{}
	for k, v := range w.Meta.Icons {
		if nk, ok := remap(k); ok {
			icons[nk] = v
		}
	}
	w.Meta.Icons = icons
	order := map[string][]string{}
	for k, v := range w.Meta.Order {
		if nk, ok := remap(k); ok {
			order[nk] = v
		}
	}
	w.Meta.Order = order
	tags := map[string][]string{}
	for k, v := range w.Meta.Tags {
		if nk, ok := remap(k); ok {
			tags[nk] = v
		}
	}
	w.Meta.Tags = tags
}

// Hit is one full-text search result.
type Hit struct {
	Rel    string
	Title  string
	Line   int
	Text   string
	IsLink bool
	Target string
}

// Search performs a case-insensitive scan over note bodies and link targets.
func (w *Workspace) Search(query string, limit int) []Hit {
	return w.SearchTags(query, nil, limit)
}

// SearchTags keeps only the nodes that carry every tag in tags.
func (w *Workspace) SearchTags(query string, tags []string, limit int) []Hit {
	return w.search(query, "", tags, limit)
}

// SearchTagged searches titles and bodies, keeping only nodes that carry tag
// when tag is not empty. An empty query with a tag lists everything tagged.
func (w *Workspace) SearchTagged(query, tag string, limit int) []Hit {
	return w.search(query, tag, nil, limit)
}

// search is the one scan behind Search, SearchTagged and SearchTags: a single
// tag (tag) or several at once (tags), all of which a node must carry.
func (w *Workspace) search(query, tag string, tags []string, limit int) []Hit {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" && strings.TrimSpace(tag) == "" && len(tags) == 0 {
		return nil
	}
	var hits []Hit
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.Children {
			if len(hits) >= limit {
				return
			}
			if tag != "" && !w.HasTag(c.Rel, tag) {
				walk(c)
				continue
			}
			if len(tags) > 0 {
				missing := false
				for _, t := range tags {
					if !w.HasTag(c.Rel, t) {
						missing = true
						break
					}
				}
				if missing {
					walk(c)
					continue
				}
			}
			switch c.Kind {
			case KindFolder:
				if q == "" || strings.Contains(strings.ToLower(c.Name), q) {
					hits = append(hits, Hit{Rel: c.Rel, Title: c.Name, IsLink: true, Target: "目录"})
				}
			case KindNote:
				body, err := w.ReadNote(c.Rel)
				if err != nil {
					continue
				}
				if q == "" {
					hits = append(hits, Hit{Rel: c.Rel, Title: c.Name, Text: "（标签匹配）"})
				} else if strings.Contains(strings.ToLower(c.Name), q) {
					hits = append(hits, Hit{Rel: c.Rel, Title: c.Name, Line: 0, Text: "（标题匹配）"})
				}
				for i, line := range strings.Split(body, "\n") {
					if q == "" || len(hits) >= limit {
						break
					}
					if strings.Contains(strings.ToLower(line), q) {
						hits = append(hits, Hit{Rel: c.Rel, Title: c.Name, Line: i + 1, Text: strings.TrimSpace(line)})
					}
				}
			case KindDoc:
				d, err := w.ReadDoc(c.Rel)
				if err != nil {
					continue
				}
				base := Hit{Rel: c.Rel, Title: c.Name, IsLink: true, Target: w.DocPath(d)}
				if q == "" || strings.Contains(strings.ToLower(d.Name), q) {
					hits = append(hits, base)
					if len(hits) >= limit {
						break
					}
				}
				// search inside the extracted document text as well
				hits = w.matchDoc(base, c.Rel, q, limit, hits)
			case KindLink:
				l, err := w.ReadLink(c.Rel)
				if err != nil {
					continue
				}
				if q == "" || strings.Contains(strings.ToLower(l.Target), q) || strings.Contains(strings.ToLower(c.Name), q) {
					hits = append(hits, Hit{Rel: c.Rel, Title: c.Name, IsLink: true, Target: l.Target})
				}
			}
			walk(c)
		}
	}
	walk(w.Tree)
	return hits
}

// Counts reports how many folders, notes and links exist.
func (w *Workspace) Counts() (folders, notes int, links, docs int) {
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.Children {
			switch c.Kind {
			case KindFolder:
				folders++
			case KindNote:
				notes++
			case KindDoc:
				docs++
			default:
				links++
			}
			walk(c)
		}
	}
	walk(w.Tree)
	return
}

func (w *Workspace) noteExt() string {
	if w.Meta.Encrypted {
		return secureNoteExt
	}
	return plainNoteExt
}

func (w *Workspace) uniqueName(parentRel, base, ext string) string {
	candidate := base + ext
	for i := 2; ; i++ {
		_, err := os.Stat(w.abs(pathJoin(parentRel, candidate)))
		if err != nil {
			return candidate
		}
		candidate = fmt.Sprintf("%s (%d)%s", base, i, ext)
	}
}

func (w *Workspace) abs(rel string) string {
	if rel == "" {
		return w.Root
	}
	return filepath.Join(w.Root, filepath.FromSlash(rel))
}

func (w *Workspace) displayName(rel string) string {
	if rel == "" {
		if w.Meta.Name != "" {
			return w.Meta.Name
		}
		return "知识库"
	}
	return trimExt(baseName(rel))
}

func (w *Workspace) welcomeRel() string {
	for _, c := range w.Tree.Children {
		if c.Kind == KindNote && strings.HasPrefix(c.Name, "欢迎使用") {
			return c.Rel
		}
	}
	return ""
}

// AssetsDir is where pasted files are stored.
func (w *Workspace) AssetsDir() string {
	return filepath.Join(w.Root, assetsDir)
}

// ---- crypto ----

func deriveKey(password string, salt []byte) []byte {
	k, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	if err != nil {
		panic(err)
	}
	return k
}

func verifyValue(key []byte) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(verifyLabel))
	return base64.StdEncoding.EncodeToString(m.Sum(nil))
}

func (w *Workspace) encrypt(plain []byte) ([]byte, error) {
	return sealWith(w.key, plain)
}

func (w *Workspace) decrypt(blob []byte) ([]byte, error) {
	return openWith(w.key, blob)
}

// sealWith encrypts with an explicit key: the password change re-seals files
// with the new key before the workspace adopts it.
func sealWith(key, plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := append([]byte(encMagic), nonce...)
	return gcm.Seal(out, nonce, plain, nil), nil
}

func openWith(key, blob []byte) ([]byte, error) {
	if len(blob) < len(encMagic) || string(blob[:len(encMagic)]) != encMagic {
		return nil, errors.New("文件不是加密格式")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	body := blob[len(encMagic):]
	if len(body) < gcm.NonceSize() {
		return nil, errors.New("密文长度错误")
	}
	nonce, ct := body[:gcm.NonceSize()], body[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ct, nil)
}

func pathJoin(dir, name string) string {
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

func baseName(rel string) string {
	if i := strings.LastIndex(rel, "/"); i >= 0 {
		return rel[i+1:]
	}
	return rel
}

func trimExt(name string) string {
	lower := strings.ToLower(name)
	for _, ext := range []string{secureNoteExt, plainNoteExt, linkExt, docExt, ".markdown", ".txt"} {
		if strings.HasSuffix(lower, ext) {
			return name[:len(name)-len(ext)]
		}
	}
	return name
}

func sanitizeName(name string) string {
	name = strings.TrimSpace(name)
	var b strings.Builder
	for _, r := range name {
		switch r {
		case '\\', '/', ':', '*', '?', '"', '<', '>', '|', '\n', '\r', '\t':
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	out = strings.TrimRight(out, ".")
	if len(out) > 80 {
		out = out[:80]
	}
	return out
}

func linkDefaultName(l Link) string {
	if l.Kind == "url" {
		t := strings.TrimPrefix(strings.TrimPrefix(l.Target, "https://"), "http://")
		if i := strings.IndexAny(t, "/?#"); i > 0 {
			t = t[:i]
		}
		if t != "" {
			return t
		}
		return "网页链接"
	}
	base := filepath.Base(l.Target)
	if base == "." || base == string(filepath.Separator) {
		return "本地链接"
	}
	return trimExt(base)
}

func welcomeText(name string) string {
	text := `# 欢迎使用 %NAME%

这是一个**本地优先**的个人知识库：数据就是你选择的那个目录里的普通文件，
可以用任何 Markdown 编辑器、Git 或云盘直接读写。

## 三分钟上手

- 左侧页签可在 **目录 / 标签 / 日历** 之间切换
- 目录树右键：新建笔记、目录、链接、文档；重命名、标签、图标、移动、排序
- 目录可以无限分级，文件与目录都能换图标
- 工具栏最左的 ☰ 可以收起或展开左侧栏

## 即时渲染

点任意段落即可就地编辑：该段显示源码，下方实时渲染。
Ctrl+S 保存，Esc 放弃，Ctrl+Enter 提交。

> 引用、**粗体**、*斜体*、行内代码、列表、表格、代码块都按 Markdown 渲染。

` + "```go" + `
func main() {
	fmt.Println("hello tbase")
}
` + "```" + `

## 双向链接

在正文里写 [[笔记名]]，保存后文末会出现「链接到」与「反向链接」面板，
目标笔记里也会自动记下来源。试着链接到 [[读书笔记]]。

## 标签与日历

1. 右上角「标签」给笔记加自定义标签
2. 侧栏「标签」页签按标签筛选，标签胶囊也能直接点
3. 侧栏「日历」页签点击日期，筛出当天创建或修改的内容
4. Ctrl+F 搜索标题、正文，以及 Word/Excel/PPT 抽取出的正文
`
	return strings.ReplaceAll(text, "%NAME%", name)
}
