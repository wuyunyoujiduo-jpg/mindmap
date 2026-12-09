package main

import (
	"hash/maphash"
	"log"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/egoist/mygo/ui"
)

// The app's state in parts, each written as it says (MyGo 1.0's stores,
// 0.120).
//
// From 0.119 to 0.120 every field of the app's that no key names was
// printed after each making of a part and at each nudge (0.8 ms each, a
// card of 收集's made counting as one), to find what a handler changed
// without saying. Now a function that writes a part says so at its
// head, defer wrote(inLib|inMap), as a store's Update says what it
// changes; tools/declwrites puts those lines in, from what each function
// writes, and CI's test job checks them (go run ./tools/declwrites
// -check). A nudge prints only the parts written since the last; the
// parts made print only what they wrote of their own (caches). What a
// test finds changed and not said fails it (undeclaredFails); the app
// looks once a second for what was not said, and takes it in. A region
// of the window follows the parts its view reads, which the tool works
// out too: region(inMap|inLib, …), made anew as one of them changes
// (gens), not at every change of any.

// part is a set of the parts of the app's state.
type part uint32

const (
	inServices part = 1 << iota // what the app works through: the system, the AI, the clock
	inCfg                       // the settings kept
	inMaps                      // the maps' folder, their analyses, versions and steps
	inMap                       // the open map: its file, what is chosen of it, its views
	inDia                       // the 图解 of topics
	inLib                       // 收集: the clips, the details, the videos, the secrets
	inTasks                     // 今天: the tasks, the reminders, the calendars
	inAI                        // the assistant
	inSkills                    // 技能
	inSync                      // the sync, the backups
	inPlugins                   // what is downloaded: the plugin, the Android app's updates
	inWindows                   // the windows over the page: the palette, the settings…
	inPlace                     // the place shown, the left column, the panel's room
	inMeasure                   // the texts measured, as kept on the disk
	inMemo                      // what is worked out once for many frames (memo)
	inViews                     // what the views keep of their own (the package's maps)
	partEnd
)

// allParts is every part; partCount how many there are.
const (
	allParts  = partEnd - 1
	partCount = 16
)

// partCount is right.
var (
	_ [partEnd - 1<<partCount]int
	_ [1<<partCount - partEnd]int
)

// partFields are the fields of the app's each part is of; inViews's are
// the package's maps of the views. The hot fields (statemark.go) are of
// none: the parts with keys follow them.
var partFields = map[part]string{
	inServices: "plat now second main noMotion noLocalModel post async sendAI sendDeepSeek embed syncRun syncCheckRepo syncPeek pluginGet apkGet installer inbox reader listener cover coverFrames coverSince vault",
	inCfg:      "cfg",
	inMaps:     "dir versions lastSnap renames mapMetas mapMetaMod mapMetaFor mapMetaLooked mapMetaVersion mapWorking mapAuto mapAutoAt mapAutoFailed mapAutoSkip mapErr mapClipsSig mapClipsList mapIndex othersIndex othersSig nameTitle nameLive dirID movedOut hists histAt histUsed views nodeIdx placesKey placesList relatedKey relatedNode relatedWait relatedClips relatedNodes",
	inMap:      "path file doc conflict broken brokenErr saveErr nav wrap notePic clip clipAssets clipText clipCut clipFrom diaSwept diaSweptFor imageBusy zoomHold focus lens lensMemo lensRuns linkFrom relFrom floatDrag floatMoved floatAt historyList historySel historyFile historyDiff codeStat outlineBlock outlineAnchor outlineEnd outlineRowAt outlineDragFrom outlinePressed outlineDragSeen outlineDragY outlineLists search searchOpen tagDraft tagFocus tagOffered tagOfferAt tagCaret tagCaretTTL tagDismissed panning panLast panAt panV glide carry carryOver carryAt hold exportCam attachRef taskFilter renamingSheet sheetTitle structureOpen panelTab presenting slides slideIndex slideStep tlWeeks tlDrag tlScroll boardLists boardReveal lightbox panelShow pinchFrom pinching pinchStep pinchAt bitmaps pictureBusy copies",
	inDia:      "dias diaMod diaFor diaVersion diaLooked diaDueKey diaDue diaChangeKey diaChanged dia diaBusy diaSince diaErr diaErrFor diaHover diaBare figNat figLast diaZoom diaReveal diaFocus mentionOf",
	inLib:      "lib libSel libQuery libKind barOpen barKind keptLast writeRefocus writeRefs libDay libCat libTag libQueue libWorking libStatus libErr libNeedKey libMod libTagText libSynText libSynFor libSynEditing libConfirm fetchPage qvecs qPending embedBusy embedErr libQueryAt libHitsFor libHitsList relatedFor relatedList dupe collect libReview libWalk clipTagsFor clipTagsOf clipTagsList clipPlaces nearPlaces nearOf clipPlacing clipPlaceErr libReveal secretShown vaultUntil vaultAsk drafts marking copied copiedUntil vids videoMuted videoBig grabs vidLens vidPosterAsked vidPosterHas vidShots embedTotal embedLeft embedSince embedResult orgTotal orgDone orgSince orgResult cardFor cardOpts cardShowDate cardShowSource cardSource cardOpen writePicks",
	inTasks:    "tasks waitingShown reminded remindedDay remindedAt handed alarmsKey alarmsBusy holidaysAsked cal homeDraft board boardHead boardBody",
	inAI:       "ai aiOpen voice",
	inSkills:   "skills",
	inSync:     "syncBusy syncMsg syncErr syncCheck syncAt syncTried syncHold syncLast syncDrafts syncStore syncStoreOf syncView syncMoved syncSwitch merges mergeOpen mergesOf syncChecking syncByHand backupBusy backupErr restoreAsk restoring backups",
	inPlugins:  "pluginBusy pluginErr pluginNote pluginDone pluginSize pluginCancel pluginSince pluginResult pluginChecking embedDrafts embedTest apk",
	inWindows:  "paletteOpen paletteMode paletteQuery paletteIndex paletteShown cheatsOpen cheatsFind historyOpen mcpOpen mcpTab linkDraft captureText captureWhere captureErr settingsOpen settingsTab settingsHome tourStep templatesOpen tplList fromTextOpen fromText fromTextIndent shotAlert shotAlertTitle shotAlertMsg shotAlertSettings recordingKey keyErr iconBitmaps atLogin confirmDelete deletePath",
	inPlace:    "mode libOpen projOpen projFolder skillsOpen backTo drawer panelSheet drawerWas panelOff panelWidth resizingPanel sideFocus renaming renameText tagQuery tagFilter treeReveal treeQuick escLeave tagAdding tagNew tagRenaming tagRenameText folds windowUp",
	inMeasure:  "measuredKept measureSaved measureCheck",
	inMemo:     "memo",
	inViews:    "datePicks picks windowFlags sheetsOpen circleTicked waits tagColors",
}

// viewMaps are inViews's maps, by name, as partFields says them.
func viewMaps() []any {
	return []any{datePicks, picks, windowFlags, sheetsOpen, circleTicked, waits, tagColors}
}

// partField is, by the app's field's index, the part it is of: none for
// a hot field and a handle of what was made (ui.Element).
var partField, partIndex = func() ([]part, [][]int) {
	t := reflect.TypeFor[app]()
	of := make([]part, t.NumField())
	byName := map[string]part{}
	for p, names := range partFields {
		if p == inViews {
			continue
		}
		for _, n := range strings.Fields(names) {
			byName[n] = p
		}
	}
	idx := make([][]int, partCount)
	for i := range t.NumField() {
		if p, ok := byName[t.Field(i).Name]; ok {
			of[i] = p
			idx[bitOf(p)] = append(idx[bitOf(p)], i)
		}
	}
	return of, idx
}()

func bitLen(u uint32) int {
	n := 0
	for u != 0 {
		n++
		u >>= 1
	}
	return n
}

// bitOf is the index of the one part p.
func bitOf(p part) int { return bitLen(uint32(p)) - 1 }

// dirtyParts are the parts written since the last nudge looked;
// builtParts those written by the making of the views (caches), which
// are taken as they are once it is done.
var dirtyParts, builtParts atomic.Uint32

// wrote says that what runs wrote the parts m of the app's state: the
// next nudge prints them again, and the parts that show them are made
// anew if they changed. It is the first line of each function that
// writes them, deferred (tools/declwrites).
func wrote(m part) {
	if wroteHook != nil {
		wroteHook()
	}
	if building || aside > 0 {
		builtParts.Or(uint32(m))
	} else {
		dirtyParts.Or(uint32(m))
	}
}

// wroteHook, set by a test, runs before each wrote.
var wroteHook func()

// aside counts what is run as the views are made beside the making of a
// part (the frame's own work in pre, a part's key, the effects a redraw
// wakes): what it writes is the views' own, as a making's.
var aside int

// asViews runs fn as the views are made: what it writes is theirs, taken
// as it is once it is done.
func asViews(fn func()) {
	aside++
	defer func() {
		aside--
		settleBuilt()
	}()
	fn()
}

// wroteAt says that what v points to was written: a field's words, a
// flag, a day, bound to what shows it (bound, switchRow, dateField). It is
// of the part of the app's field it is in, if it is in one's.
func wroteAt[T any](v *T) {
	p := uintptr(unsafe.Pointer(v))
	for a := range printed {
		base := uintptr(unsafe.Pointer(a))
		if p < base || p >= base+unsafe.Sizeof(*a) {
			continue
		}
		off := p - base
		if i := sort.Search(len(appFieldEnds), func(i int) bool { return appFieldEnds[i] > off }); i < len(appFieldEnds) {
			wrote(partField[i])
		}
		return
	}
	wrote(inViews)
}

// appFieldEnds are where each of the app's fields ends, by its index.
var appFieldEnds = func() []uintptr {
	t := reflect.TypeFor[app]()
	out := make([]uintptr, t.NumField())
	for i := range t.NumField() {
		f := t.Field(i)
		out[i] = f.Offset + f.Type.Size()
	}
	return out
}()

// printed are the apps whose state is followed, with the prints of their
// fields as last looked at, by the field's index; viewsPrinted is
// inViews's.
var (
	printed      = map[*app][]uint64{}
	viewsPrinted uint64
)

var markSeed = maphash.MakeSeed()

// fieldPrint prints the app's field i, one number.
func fieldPrint(v reflect.Value, i int) uint64 {
	var h maphash.Hash
	h.SetSeed(markSeed)
	printValue(&h, v.Field(i), 2)
	return h.Sum64()
}

func viewsPrint() uint64 {
	var h maphash.Hash
	h.SetSeed(markSeed)
	for _, m := range viewMaps() {
		printValue(&h, reflect.ValueOf(m), 2)
	}
	return h.Sum64()
}

// follow begins to follow a's state, as it is.
func follow(a *app) {
	v := reflect.ValueOf(a).Elem()
	prints := make([]uint64, len(partField))
	for i, p := range partField {
		if p != 0 {
			prints[i] = fieldPrint(v, i)
		}
	}
	printed[a] = prints
	viewsPrinted = viewsPrint()
}

// printParts prints the parts m of every app followed again, takes them as
// they are, and says the fields that changed (names, when asked) and
// their parts.
func printParts(m part, names bool) (changed part, fields []string) {
	if m == 0 {
		return 0, nil
	}
	if m&inViews != 0 {
		if p := viewsPrint(); p != viewsPrinted {
			viewsPrinted = p
			changed |= inViews
			if names {
				fields = append(fields, "(the views' own)")
			}
		}
	}
	for a, prints := range printed {
		v := reflect.ValueOf(a).Elem()
		for b := 0; b < bitOf(inViews); b++ {
			if m&(1<<b) == 0 {
				continue
			}
			for _, i := range partIndex[b] {
				if p := fieldPrint(v, i); p != prints[i] {
					prints[i] = p
					changed |= 1 << b
					if names {
						fields = append(fields, v.Type().Field(i).Name)
					}
				}
			}
		}
	}
	return changed, fields
}

// printsGen counts the changes of the state that no key of a part made
// names, of any part (a dot's breaths, liveDot); partGen counts each
// part's, which the regions follow (gens).
var (
	printsGen int
	partGen   [partCount]int
)

// gens counts the changes of the parts m: a region's key, made anew as
// one of them changes.
func gens(m part) int {
	n := 0
	for b := range partGen {
		if m&(1<<b) != 0 {
			n += partGen[b]
		}
	}
	return n
}

// changedParts takes in the parts that changed: the parts made follow.
func changedParts(m part) {
	if m == 0 {
		return
	}
	printsGen++
	for b := range partGen {
		if m&(1<<b) != 0 {
			partGen[b]++
		}
	}
}

// markTrace, set by a test, hears the fields a nudge found changed.
var markTrace func(fields []string)

// settleWrites looks at the parts written since it last did: what a
// nudge does before the parts made look at their keys. It tells whether
// any changed.
func settleWrites() bool {
	settleBuilt() // what the views wrote since they were made, but of the parts written too
	m := part(dirtyParts.Swap(0))
	changed, fields := printParts(m, markTrace != nil)
	if changed != 0 && markTrace != nil {
		markTrace(fields)
	}
	if undeclaredCheck && notMaking() {
		changed |= checkUndeclared("nudge")
	}
	changedParts(changed)
	return changed != 0
}

// settleBuilt takes what the making of the views wrote of the state as
// it is (caches), but what a handler wrote meanwhile, which the next
// nudge looks at.
func settleBuilt() {
	if !notMaking() {
		return // a part made in one being made, or a key: once the making is done
	}
	m := part(builtParts.Swap(0)) &^ part(dirtyParts.Load())
	printParts(m, false)
	if undeclaredCheck {
		changedParts(checkUndeclared("made"))
	}
}

// notMaking tells that no part is being made nor anything run as the
// views are: what ran wrote and said all it wrote (a function says it as
// it returns, deferred).
func notMaking() bool { return !building && aside <= 0 }

// changedAside makes anew the parts that follow the state for a change
// made as the views are (the tick's, run by the redraw after the nudge
// looked): the making after takes it in.
func changedAside() {
	if settleWrites() {
		nudge()
	}
}

// The net: what was written and not said.

// undeclaredCheck is set by the tests: every part not said written is
// printed again at each nudge and each making, and a change found is
// noted (undeclared, which the test fails on: undeclaredFails) and taken in.
var undeclaredCheck bool

// undeclared are the fields found changed and not said, by where.
var undeclared = map[string]int{}

func checkUndeclared(where string) part {
	m := allParts &^ part(dirtyParts.Load()) &^ part(builtParts.Load())
	changed, fields := printParts(m, true)
	for _, f := range fields {
		undeclared[where+": "+f]++
	}
	if len(fields) > 0 && checkHook != nil {
		checkHook(where, fields)
	}
	return changed
}

// checkHook, set by a test, hears what checkUndeclared found.
var checkHook func(where string, fields []string)

// safetyAt is when the app last looked at every part for what was
// written and not said (safetyNet), and safetyWait whether it is to look
// again by itself.
var (
	safetyAt   time.Time
	safetyWait bool
)

// safetyNet looks at every part, once a second as the views are asked
// for, for what a function wrote without saying (declwrites missed it):
// the parts made follow it, and the log says which. The tests fail on
// it (undeclaredCheck), so it is for what they do not go through.
func safetyNet(c *ui.Context, now time.Time) {
	if undeclaredCheck {
		return
	}
	if now.Sub(safetyAt) < time.Second {
		if !safetyWait { // looked at a moment ago: again in a second, if nothing asks before
			safetyWait = true
			c.After(time.Second, nudge)
		}
		return
	}
	safetyAt, safetyWait = now, false
	m := allParts &^ part(dirtyParts.Load()) &^ part(builtParts.Load())
	changed, fields := printParts(m, true)
	if changed == 0 {
		return
	}
	slices.Sort(fields)
	log.Printf("状态改了而没有说（wrote）：%s", strings.Join(slices.Compact(fields), ", "))
	changedParts(changed)
	nudge()
}
