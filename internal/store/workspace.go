package store

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/nodelogicau/intentions-cli/internal/apperr"
	"github.com/nodelogicau/intentions-cli/internal/model"
	"github.com/nodelogicau/intentions-cli/internal/projection"
	"github.com/nodelogicau/intentions-cli/internal/temporal"
)

// Resolution records how a workspace was found.
type Resolution struct {
	Root    string `json:"root"`
	FoundBy string `json:"found_by"`          // flag | env | marker | pointer
	Pointer string `json:"pointer,omitempty"` // absolute path of the .intentions file
}

// Workspace is an opened Intentions directory.
type Workspace struct {
	Root   string
	Config Config
}

// Discover locates a workspace: explicit dir, then $INTENTIONS_WORKSPACE, then
// an upward search from the working directory for intentions.yaml or a
// .intentions pointer. An environment variable naming a directory without the
// marker is an error, never a fallback to the search.
func Discover(explicit string) (*Workspace, *Resolution, error) {
	if explicit != "" {
		return openExplicit(explicit, "flag")
	}
	if env := os.Getenv(EnvWorkspace); env != "" {
		return openExplicit(env, "env")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, nil, err
	}
	return DiscoverFrom(cwd)
}

// DiscoverFrom walks up from dir.
func DiscoverFrom(dir string) (*Workspace, *Resolution, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, nil, err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ConfigFile)); err == nil {
			ws, err := Open(dir)
			if err != nil {
				return nil, nil, err
			}
			return ws, &Resolution{Root: ws.Root, FoundBy: "marker"}, nil
		}
		pointer := filepath.Join(dir, PointerFile)
		if target, ok, perr := readPointer(pointer); perr != nil {
			return nil, nil, perr
		} else if ok {
			if _, err := os.Stat(filepath.Join(target, ConfigFile)); err != nil {
				return nil, nil, apperr.NoWorkspace("%s points at %s, which has no %s", pointer, target, ConfigFile)
			}
			ws, err := Open(target)
			if err != nil {
				return nil, nil, err
			}
			return ws, &Resolution{Root: ws.Root, FoundBy: "pointer", Pointer: pointer}, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, nil, apperr.ErrNoWorkspace
		}
		dir = parent
	}
}

func openExplicit(dir, foundBy string) (*Workspace, *Resolution, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, nil, err
	}
	if _, err := os.Stat(filepath.Join(abs, ConfigFile)); err != nil {
		return nil, nil, apperr.NoWorkspace("%s has no %s", abs, ConfigFile)
	}
	ws, err := Open(abs)
	if err != nil {
		return nil, nil, err
	}
	return ws, &Resolution{Root: ws.Root, FoundBy: foundBy}, nil
}

// readPointer reads a .intentions file: its first non-blank, non-comment line
// is a path, resolved against the file's own directory.
func readPointer(path string) (string, bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", false, nil
		}
		return "", false, err
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !filepath.IsAbs(line) {
			line = filepath.Join(filepath.Dir(path), line)
		}
		return filepath.Clean(line), true, nil
	}
	return "", false, apperr.NoWorkspace("%s is empty", path)
}

// Open reads a workspace at root and validates its configuration.
func Open(root string) (*Workspace, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(abs, ConfigFile))
	if err != nil {
		return nil, apperr.NoWorkspace("%s has no %s", abs, ConfigFile)
	}
	cfg, err := ParseConfig(data)
	if err != nil {
		return nil, apperr.Usage("%v", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, apperr.Usage("%v", err)
	}
	return &Workspace{Root: abs, Config: cfg}, nil
}

// Init creates a workspace at dir. It refuses when the marker exists.
func Init(dir string, cfg Config) (*Workspace, []string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, nil, err
	}
	if _, err := os.Stat(filepath.Join(abs, ConfigFile)); err == nil {
		return nil, nil, apperr.Runtime(fmt.Errorf("%s already contains %s", abs, ConfigFile))
	}
	if err := cfg.Validate(); err != nil {
		return nil, nil, apperr.Usage("%v", err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, nil, err
	}
	var created []string
	data, err := cfg.Marshal()
	if err != nil {
		return nil, nil, err
	}
	if err := os.WriteFile(filepath.Join(abs, ConfigFile), data, 0o644); err != nil {
		return nil, nil, err
	}
	created = append(created, ConfigFile)
	for _, t := range model.Types {
		if err := os.MkdirAll(filepath.Join(abs, t.Dir()), 0o755); err != nil {
			return nil, nil, err
		}
		created = append(created, t.Dir()+"/")
	}
	ws := &Workspace{Root: abs, Config: cfg}
	if err := ws.WriteIndex(&Index{Format: cfg.Format}); err != nil {
		return nil, nil, err
	}
	created = append(created, IndexFile)
	if err := os.WriteFile(filepath.Join(abs, ConventionsFile), []byte(conventionsStub), 0o644); err != nil {
		return nil, nil, err
	}
	created = append(created, ConventionsFile)
	return ws, created, nil
}

const conventionsStub = `# Conventions

Prose for agents and people. Validation never reads this file.

## Activity terms

Terms are lowercase kebab-case, matched by exact equality between an
intention's ` + "`activity`" + ` and an availability's ` + "`conditional`" + `.

- deep-work
- meeting

## Termini

A terminus is titled as a practice the person chooses to keep doing, not as
who they are and not as a task: *following through*, never *being someone who
follows through* and never *follow through on the pack*. Two questions test
it. Could it ever be done? A terminus never is. What is it for? *Keeping the
garden alive* is never done either, but where it is for something further,
such as *appreciating nature*, that is the terminus. Only the person can say.

Every intention that is not a terminus reaches a firm terminus of its own
subject through ` + "`serves`" + `; one that does not is refused. A terminus grounds
nothing until the person, by their own act, has made it firm: a harness may
draft one, only the person firms it.
`

// WritePointer writes a .intentions pointer file in dir naming target. A
// pointer already naming the same target is left alone; one naming a
// different workspace is refused rather than silently redirecting every verb
// run in that tree.
func WritePointer(dir, target string) (string, error) {
	p := filepath.Join(dir, PointerFile)
	content := target + "\n"
	if existing, err := os.ReadFile(p); err == nil {
		if strings.TrimSpace(string(existing)) == strings.TrimSpace(content) {
			return p, nil
		}
		return p, apperr.Runtime(fmt.Errorf("%s already points at %s", p, strings.TrimSpace(string(existing))))
	}
	if err := atomicWrite(p, []byte(content)); err != nil {
		return "", err
	}
	return p, nil
}

// Path returns the absolute path of an object file in the workspace's layout.
func (w *Workspace) Path(t model.Type, id string) string {
	return filepath.Join(w.Root, filepath.FromSlash(RelPath(w.Config.Format, t, id)))
}

// RelPath returns the workspace-relative path of an object file under a
// format, with forward slashes: in its type directory, and from
// intentions/0.3 in the month its id was minted in. The path comes from the
// id alone, so no edit moves a file. An id with no month has no place in the
// 0.3 layout; validation reports it, and it is given its flat path here.
func RelPath(format string, t model.Type, id string) string {
	if model.Derives(format) {
		if m, ok := model.MonthOf(id); ok {
			return t.Dir() + "/" + m + "/" + id + ".yaml"
		}
	}
	return flatPath(t, id)
}

func flatPath(t model.Type, id string) string { return t.Dir() + "/" + id + ".yaml" }

// strays lists the files an id has other than at its derived path, which a
// branch cut before migration can leave under intentions/0.3.
func (w *Workspace) strays(t model.Type, id string) []string {
	if !model.Derives(w.Config.Format) || !model.ValidID(id) {
		return nil
	}
	dir := filepath.Join(w.Root, t.Dir())
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != dir && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if d.Name() == id+".yaml" && p != w.Path(t, id) {
			out = append(out, p)
		}
		return nil
	})
	return out
}

// ReadObject reads one object by id, or computes the occurrence an address
// names.
func (w *Workspace) ReadObject(id string) (model.Object, model.Problems, error) {
	if _, _, ok := model.SplitAddress(id); ok {
		g, err := w.Load()
		if err != nil {
			return nil, nil, err
		}
		in, err := g.Occurrence(id)
		if err != nil {
			return nil, nil, err
		}
		return in, nil, nil
	}
	t, ok := model.TypeOfID(id)
	if !ok {
		return nil, nil, apperr.NotFound("%q is not an identifier", id)
	}
	data, err := os.ReadFile(w.Path(t, id))
	if os.IsNotExist(err) {
		switch stray := w.strays(t, id); len(stray) {
		case 0:
		case 1:
			data, err = os.ReadFile(stray[0])
		default:
			return nil, nil, apperr.Runtime(fmt.Errorf("%s has %d files and none is at the path its id derives; keep one (`intentions validate` names them)", id, len(stray)))
		}
	}
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, apperr.NotFound("%s does not exist", id)
		}
		return nil, nil, err
	}
	obj, probs, err := model.Decode(data, t)
	if err != nil {
		return nil, nil, apperr.Runtime(fmt.Errorf("%s: %v", RelPath(w.Config.Format, t, id), err))
	}
	obj.SetFormat(w.Config.Format)
	return obj, probs, nil
}

// WriteObject stamps the object's version, serialises it, writes the file
// atomically, and upserts the index entry.
func (w *Workspace) WriteObject(obj model.Object) error {
	// An object is written in its workspace's format, whatever it was built
	// as: a new object in a 0.1 workspace is a 0.1 object.
	obj.SetFormat(w.Config.Format)
	if in, ok := obj.(*model.Intention); ok && in.IsDerived() {
		return fmt.Errorf("internal: %s is an occurrence address and cannot be written", in.ID)
	}
	if _, err := projection.Stamp(obj); err != nil {
		return err
	}
	data, err := model.Encode(obj)
	if err != nil {
		return err
	}
	path := w.Path(obj.GetType(), obj.GetID())
	// A misplaced file moves to its own path when it is next written, so a
	// write never leaves two. One that already has a copy there is left for
	// the person, since the two may differ.
	var stray []string
	if _, err := os.Stat(path); os.IsNotExist(err) {
		stray = w.strays(obj.GetType(), obj.GetID())
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := atomicWrite(path, data); err != nil {
		return err
	}
	for _, p := range stray {
		if p == path {
			continue
		}
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	idx, err := w.ReadIndex()
	if err != nil {
		idx = &Index{Format: w.Config.Format}
	}
	idx.Format = w.Config.Format
	idx.Upsert(EntryFor(obj))
	return w.WriteIndex(idx)
}

// atomicWrite writes data to a temporary file beside path and renames it
// over path, so a failure leaves the previous file intact.
func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return err
	}
	return nil
}

// FileProblem is a file that could not be read as an object.
type FileProblem struct {
	Path string `json:"path"`
	ID   string `json:"id,omitempty"`
	Err  string `json:"error"`
}

// Misplaced is an object file that is not at the path its id derives under
// intentions/0.3. It is still read, unless the same id also has a file at the
// right path, in which case that one is.
type Misplaced struct {
	ID   string
	Path string
	Want string // empty when the id derives no month
	Used bool   // whether this is the file the object was read from
}

// Loaded is one object with where it came from and what was wrong with it.
type Loaded struct {
	Object   model.Object
	Path     string // workspace-relative
	FileID   string // id implied by the file name
	Problems model.Problems
}

// Graph is the whole workspace in memory.
type Graph struct {
	Format     string // the workspace's format version every object was read under
	Objects    map[string]model.Object
	Loaded     map[string]*Loaded
	Order      []string // ids sorted
	Unreadable []FileProblem
	Misplaced  []Misplaced
	// Ctx is the workspace's resolver context with no now: what a cadence
	// needs to be expanded.
	Ctx       temporal.Context
	act       act
	pending   []*model.Intention // instances a reference needs, written with the object that refers to them
	inbound   map[string][]model.Inbound
	referrers map[string][]string
}

// Get implements model.Graph.
func (g *Graph) Get(id string) (model.Object, bool) {
	o, ok := g.Objects[id]
	return o, ok
}

// Inbound implements model.Graph: serves references targeting id.
func (g *Graph) Inbound(id string) []model.Inbound { return g.inbound[id] }

// Referrers returns the ids of every object with an outbound reference to id.
func (g *Graph) Referrers(id string) []string { return g.referrers[id] }

// Desires returns every desire in id order.
func (g *Graph) Desires() []*model.Desire {
	var out []*model.Desire
	for _, id := range g.Order {
		if o, ok := g.Objects[id].(*model.Desire); ok {
			out = append(out, o)
		}
	}
	return out
}

// Intentions returns every intention in id order.
func (g *Graph) Intentions() []*model.Intention {
	var out []*model.Intention
	for _, id := range g.Order {
		if o, ok := g.Objects[id].(*model.Intention); ok {
			out = append(out, o)
		}
	}
	return out
}

// Availabilities returns every availability in id order.
func (g *Graph) Availabilities() []*model.Availability {
	var out []*model.Availability
	for _, id := range g.Order {
		if o, ok := g.Objects[id].(*model.Availability); ok {
			out = append(out, o)
		}
	}
	return out
}

// Commitments returns every commitment in id order.
func (g *Graph) Commitments() []*model.Commitment {
	var out []*model.Commitment
	for _, id := range g.Order {
		if o, ok := g.Objects[id].(*model.Commitment); ok {
			out = append(out, o)
		}
	}
	return out
}

// Resolutions returns every resolution record in id order.
func (g *Graph) Resolutions() []*model.Resolution {
	var out []*model.Resolution
	for _, id := range g.Order {
		if o, ok := g.Objects[id].(*model.Resolution); ok {
			out = append(out, o)
		}
	}
	return out
}

// Instances returns the intentions carrying instance-of the given recurring
// intention, retired ones included, in id order.
func (g *Graph) Instances(recurring string) []*model.Intention {
	var out []*model.Intention
	for _, in := range g.Intentions() {
		if in.InstanceOf() == recurring {
			out = append(out, in)
		}
	}
	return out
}

// Add registers an object (used by write paths to check a proposed state). An
// instance replaces the derived occurrence it stands in for.
func (g *Graph) Add(obj model.Object) {
	if in, ok := obj.(*model.Intention); ok && in.Occurrence != "" && !in.IsDerived() {
		g.drop(model.Address(in.InstanceOf(), in.Occurrence))
	}
	if _, exists := g.Objects[obj.GetID()]; !exists {
		g.Order = append(g.Order, obj.GetID())
		sort.Strings(g.Order)
	}
	g.Objects[obj.GetID()] = obj
	g.index()
}

func (g *Graph) index() {
	g.inbound = map[string][]model.Inbound{}
	g.referrers = map[string][]string{}
	for _, id := range g.Order {
		obj := g.Objects[id]
		for _, ref := range obj.Refs() {
			g.referrers[ref] = append(g.referrers[ref], id)
		}
		switch o := obj.(type) {
		case *model.Intention:
			for _, r := range o.Serves {
				g.inbound[r.ID] = append(g.inbound[r.ID], model.Inbound{From: id, Role: r.Role})
			}
		case *model.Desire:
			for _, r := range o.Serves {
				g.inbound[r.ID] = append(g.inbound[r.ID], model.Inbound{From: id, Role: r.Role})
			}
		}
	}
}

// drop forgets an object, for a derived occurrence whose instance now exists.
func (g *Graph) drop(id string) {
	if _, ok := g.Objects[id]; !ok {
		return
	}
	delete(g.Objects, id)
	for i, x := range g.Order {
		if x == id {
			g.Order = append(g.Order[:i:i], g.Order[i+1:]...)
			break
		}
	}
}

// Load reads every object file in the type directories. Files that do
// not parse are recorded in Unreadable rather than aborting the load; files
// whose id disagrees with their name are loaded under the file's id so that
// validation can report the mismatch.
func (w *Workspace) Load() (*Graph, error) {
	return w.loadAs(w.Config.Format)
}

// loadAs reads the workspace under a format's layout and rules, which
// migration uses to see where an interrupted run got to.
func (w *Workspace) loadAs(format string) (*Graph, error) {
	g := &Graph{Format: format, Ctx: w.Config.Context(time.Time{}), Objects: map[string]model.Object{}, Loaded: map[string]*Loaded{}}
	for _, t := range model.Types {
		files, err := w.objectFiles(format, t)
		if err != nil {
			return nil, err
		}
		byID := map[string][]string{}
		for _, rel := range files {
			id := strings.TrimSuffix(filepath.Base(rel), ".yaml")
			byID[id] = append(byID[id], rel)
		}
		ids := make([]string, 0, len(byID))
		for id := range byID {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			rels := byID[id]
			use := rels[0]
			if model.Derives(g.Format) {
				want := RelPath(g.Format, t, id)
				if _, ok := model.MonthOf(id); !ok {
					want = ""
				}
				at := ""
				for _, rel := range rels {
					if rel == want {
						at = rel
					}
				}
				if at == "" && len(rels) > 1 {
					sort.Strings(rels)
					g.Unreadable = append(g.Unreadable, FileProblem{Path: rels[0], ID: id, Err: fmt.Sprintf("%s has files at %s, and none is at the path its id derives; keep one", id, strings.Join(rels, " and "))})
					continue
				}
				if at != "" {
					use = at
				}
				for _, rel := range rels {
					if rel != want {
						g.Misplaced = append(g.Misplaced, Misplaced{ID: id, Path: rel, Want: want, Used: rel == use})
					}
				}
			}
			w.loadFile(g, t, id, use)
		}
	}
	sort.Strings(g.Order)
	sort.Slice(g.Unreadable, func(i, j int) bool { return g.Unreadable[i].Path < g.Unreadable[j].Path })
	sort.Slice(g.Misplaced, func(i, j int) bool { return g.Misplaced[i].Path < g.Misplaced[j].Path })
	g.index()
	return g, nil
}

// objectFiles lists a type's object files, workspace-relative with forward
// slashes: those directly in its directory, and under intentions/0.3 those
// anywhere beneath it. The layout is chosen by format, never by looking.
func (w *Workspace) objectFiles(format string, t model.Type) ([]string, error) {
	var out []string
	root := filepath.Join(w.Root, t.Dir())
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) && p == root {
				return fs.SkipAll
			}
			return err
		}
		if p == root {
			return nil
		}
		hidden := strings.HasPrefix(d.Name(), ".")
		if d.IsDir() {
			if hidden || !model.Derives(format) {
				return fs.SkipDir
			}
			return nil
		}
		if hidden || !strings.HasSuffix(d.Name(), ".yaml") {
			return nil
		}
		rel, err := filepath.Rel(w.Root, p)
		if err != nil {
			return err
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	return out, err
}

// loadFile reads one object file into the graph.
func (w *Workspace) loadFile(g *Graph, t model.Type, fileID, rel string) {
	bad := func(msg string) {
		g.Unreadable = append(g.Unreadable, FileProblem{Path: rel, ID: fileID, Err: msg})
	}
	data, err := os.ReadFile(filepath.Join(w.Root, filepath.FromSlash(rel)))
	if err != nil {
		bad(err.Error())
		return
	}
	obj, probs, err := model.Decode(data, t)
	if err != nil {
		bad(err.Error())
		return
	}
	obj.SetFormat(g.Format)
	if _, dup := g.Objects[fileID]; dup {
		bad("duplicate id across directories")
		return
	}
	g.Objects[fileID] = obj
	g.Loaded[fileID] = &Loaded{Object: obj, Path: rel, FileID: fileID, Problems: probs}
	g.Order = append(g.Order, fileID)
}
