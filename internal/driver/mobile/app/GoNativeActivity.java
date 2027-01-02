package org.golang.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.app.NativeActivity;
import android.content.Context;
import android.content.Intent;
import android.content.pm.ActivityInfo;
import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
import android.content.res.Configuration;
import android.graphics.Rect;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.text.Editable;
import android.text.InputType;
import android.text.Selection;
import android.text.SpannableStringBuilder;
import android.text.Spanned;
import android.text.TextWatcher;
import android.text.method.DigitsKeyListener;
import android.util.Log;
import android.view.ActionMode;
import android.view.Gravity;
import android.view.KeyCharacterMap;
import android.view.Menu;
import android.view.MenuItem;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.ViewParent;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.view.accessibility.AccessibilityEvent;
import android.view.accessibility.AccessibilityManager;
import android.view.accessibility.AccessibilityNodeInfo;
import android.view.accessibility.AccessibilityNodeProvider;
import android.view.inputmethod.BaseInputConnection;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.ExtractedText;
import android.view.inputmethod.ExtractedTextRequest;
import android.view.inputmethod.InputConnection;
import android.view.inputmethod.InputMethodManager;
import android.view.KeyEvent;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.TextView;
import android.widget.TextView.OnEditorActionListener;

public class GoNativeActivity extends NativeActivity {
	private static GoNativeActivity goNativeActivity;
	private static final int FILE_OPEN_CODE = 1;
	private static final int FILE_SAVE_CODE = 2;
	private static final int FILE_OPEN_MULTI_CODE = 3;
	// A folder pick gets its own request code so onActivityResult knows to take
	// a persistable grant for it without asking DocumentsContract.isTreeUri,
	// which is API 24 and this activity targets minSdk 21 (#303).
	private static final int FILE_OPEN_FOLDER_CODE = 4;
	// Chrome's Auth Tab answers a sign-in with an https redirect through
	// onActivityResult (#1792).
	private static final int AUTH_TAB_CODE = 5;

	// The shadow EditText must advertise a real text class: an inputType with
	// no TYPE_MASK_CLASS bits reads as TYPE_NULL to the IME, and IMEs disable
	// inline composition against null-class editors (Gboard pinyin composed in
	// its own bar and never called setComposingText — found on the pre-rebrand tracker #945 device
	// pass). NO_SUGGESTIONS is intentionally NOT set (pre-rebrand tracker #1006 Phase 4): it was a
	// pre-rebrand tracker #945 band-aid that suppressed the latin autocorrect strip because, in the
	// pre-Phase-4 architecture, autocorrect's recompose of already-committed
	// words drove the pre-rebrand tracker #966 replication. Phase 4 owns the composing region and
	// clears it on every bellui-side selection change (setKeyboardState), so
	// autocorrect / inline suggestions are now safe and are wanted (the Phase 4
	// gate). CJK composition is unaffected either way.
	// AUTO_CORRECT + CAP_SENTENCES mark this as a normal prose text field, so the
	// IME offers autocorrect and suggestions at all (pre-rebrand tracker #1007). Jetpack Compose sets
	// exactly these from its own (also custom, non-EditText) input connection —
	// EditorInfo.update() ORs TYPE_TEXT_FLAG_AUTO_CORRECT whenever autocorrect is
	// on, its default, plus the capitalization flag — and a working stock field
	// (OnePlus Notes, measured: inputType=0x2c0a1) carries the identical flag set.
	// Not applied to password/number fields (autocorrect there is wrong).
	private static final int TEXT_SUGGEST_FLAGS = InputType.TYPE_TEXT_FLAG_AUTO_CORRECT
			| InputType.TYPE_TEXT_FLAG_CAP_SENTENCES;
	private static final int DEFAULT_INPUT_TYPE = InputType.TYPE_CLASS_TEXT
			| InputType.TYPE_TEXT_FLAG_MULTI_LINE
			| TEXT_SUGGEST_FLAGS;

	// -1: no keyboard applied. Distinct from every real code, which start at 0
	// and must mirror mobile.KeyboardType in driver/mobile/keyboard.go.
	private static final int NO_KEYBOARD_CODE = -1;
	private static final int DEFAULT_KEYBOARD_CODE = 0;
	private static final int SINGLELINE_KEYBOARD_CODE = 1;
	private static final int NUMBER_KEYBOARD_CODE = 2;
	private static final int PASSWORD_KEYBOARD_CODE = 3;
	// A focused widget that takes keys but is not a text editor (app.KeysKeyboard
	// in internal/driver/mobile/app/keyboard.go, no public counterpart).
	private static final int KEYS_KEYBOARD_CODE = 4;
	// A focused read-only text input (app.ReadOnlyKeyboard): the shadow takes
	// the input focus, for hardware keys, and no keyboard is shown (#1922).
	private static final int READONLY_KEYBOARD_CODE = 5;

    private native void filePickerReturned(String str);
    private native void filePickerMultiReturned(String str);
    private native void insetsChanged(int top, int bottom, int left, int right);
    private native void keyboardTyped(String str);
    private native void keyboardDone();
    private native void keyboardDismissed();
    private native void keyboardReplace(int start, int end, String str);
    private native void keyboardComposing(String str, int cursor);
    private native void keyboardComposeCommit(String str);
    private native void keyboardDelete();
    private native void keyboardInputMethod(String id);
    private native void keyboardArrow(int code, int metaState);
    private native void keyboardShortcut(int keyCode, int metaState);
    private native void keyboardSetSelection(int start, int end);
    private native void editMenuAction(int menu, int index);
    private native void editMenuDismissed(int menu);
    private native void backPressed();
    private native void trimMemory(int level);
    private native void setDarkMode(boolean dark);
    private native void accessibilityAction(int id, int kind);
    private native void accessibilityActionScrollTo(int id, int row, int col);
    private native void accessibilityTextAction(int id, int kind, int a, int b, String text);
    private native void accessibilityFocusChanged(int id, boolean focused);
    private native void setTouchExploration(boolean enabled);
    private native void openIntent(String uri);
    private native void notificationActivated(long token, int action);

	private EditText mTextEdit;
	private boolean keyboardUp = false;

	// A keyboard asked for while a web view's window had the focus. The
	// system raises one only for the focused window, so it waits until this
	// activity's window has the focus back (#2280). UI thread.
	private boolean keyboardAwaitsFocus = false;
	// Whether the IME was on screen at the last layout (API 30+), to see the
	// user close it: Back or its own hide key (#822, #806).
	private boolean imeWasVisible = false;
	// The keyboard state actually APPLIED to mTextEdit, owned by (and only ever
	// touched on) the UI thread — unlike keyboardUp, which the static
	// showKeyboard/hideKeyboard entry points set eagerly on the caller thread
	// before the UI-thread runnable has run, so it cannot answer "is the IME
	// already up for this type?" (pre-rebrand tracker #1016). NO_KEYBOARD_CODE = nothing applied.
	private int mAppliedKeyboardType = NO_KEYBOARD_CODE;
	// mTextEdit is created with DEFAULT_INPUT_TYPE. Starting at 0 instead would
	// read as TYPE_NULL already applied and skip the first switch to the keys
	// keyboard (#666).
	private int mAppliedInputType = DEFAULT_INPUT_TYPE;
	private int mAppliedImeOptions = 0;
	// Set (on the UI thread) by keyboardEditorChanged when the bound bellui editor's
	// IDENTITY changes (pre-rebrand tracker #966), consumed by the next doSetKeyboardState: that push
	// is the NEW field's seed and must reseed + restartInput unconditionally —
	// never be dropped by the composing-echo or recent-state filters (whose state
	// belongs to the previous field) and never take the sameText short-circuit
	// (two empty fields still need the restart, or the IME session — and its
	// composing word — silently spans both fields).
	private boolean mEditorChanged = false;
	// pre-rebrand tracker #1006 Phase 4 — bellui-driven flat IME transport (the Flutter
	// InputConnectionAdaptor model). mTextEdit is only the focusable host that
	// triggers the soft keyboard and vends onCreateInputConnection; its own
	// TextView document is NOT the source of truth. The IME edits a bellui-owned
	// flat buffer through BelluiInputConnection, and bellui pushes its document into
	// that buffer via setKeyboardState. The bellui Entry/RichEntry document remains
	// the single source of truth; nothing is read back out of a native view.
	//
	// mBelluiBuffer is the flat mirror the IME's InputConnection operates on
	// (BaseInputConnection maintains the composing span + selection here). bellui
	// drives its content/selection; edits made through it are forwarded to bellui
	// as rune-offset ops. A bellui-side push notifies the IMM against mTextEdit
	// (updateSelection / restartInput).
	private Editable mBelluiBuffer;
	// IME composition state. TWO DISTINCT STATES share the buffer's composing
	// span, and only one of them is this flag (pre-rebrand tracker #1021):
	//
	//   composing == true — a BELLUI-SIDE PREEDIT: the soft keyboard is building
	//   inline composition text (a CJK candidate) that bellui shows display-only
	//   and keeps OUT of its document until commit. Reported via
	//   keyboardComposing/keyboardComposeCommit; composingText holds the latest
	//   preedit so finishComposingText (accept-as-typed) can commit it. Only in
	//   this state do bellui's document and the buffer diverge, so only this state
	//   suppresses the bellui-side push (it would clobber the preedit).
	//
	//   composing == false with a buffer composing SPAN — a REGION RECOMPOSE:
	//   the IME marked already-COMMITTED text (Gboard does this to the word at
	//   the caret on every connect). The text stays committed on both sides —
	//   bellui == buffer — the span is a marker only (the platform/Flutter model),
	//   and pushes keep flowing; the span rides along in updateSelection so the
	//   IME drops it itself when the caret leaves it. Treating this state as
	//   "composing" is what deadlocked TalkBack caret moves (pre-rebrand tracker #1021).
	private boolean composing = false;
	private String composingText = "";
	// Extracted-text dirty region (pre-rebrand tracker #1009): the union of buffer regions edited
	// since the last extracted-text report to the IME, maintained by a
	// TextWatcher span on mBelluiBuffer (the TextView editor's ChangeWatcher
	// model) so every mutation path — IC ops, the DEL key's manual delete,
	// bellui re-seeds — is covered without per-site bookkeeping. Start offsets
	// are stable across later edits (the prefix above them is untouched); the
	// end is tracked in CURRENT-text coordinates alongside the accumulated
	// length delta, so the OLD-text end the ExtractedText partial contract
	// wants (partialEndOffset) is extractDirtyEndNew - extractDirtyDelta.
	// extractDirtyStart < 0 = clean (nothing to report). Serving any
	// extracted-text report resets the region — the IME's cache is then
	// current again.
	private int extractDirtyStart = -1;
	private int extractDirtyEndNew = -1;
	private int extractDirtyDelta = 0;

	// noteExtractDirty folds one buffer change — replace of [start,
	// start+before) with `after` chars — into the dirty-region union (pre-rebrand tracker #1009).
	private void noteExtractDirty(int start, int before, int after) {
		if (extractDirtyStart < 0) {
			extractDirtyStart = start;
			extractDirtyEndNew = start + after;
		} else {
			extractDirtyStart = Math.min(extractDirtyStart, start);
			if (start + before <= extractDirtyEndNew) {
				// The change lies at or before the tracked end: it shifts.
				extractDirtyEndNew += after - before;
			} else {
				// The change extends past the tracked end: the new end is the
				// change's own end (text beyond it is untouched).
				extractDirtyEndNew = start + after;
			}
			if (extractDirtyEndNew < extractDirtyStart) {
				extractDirtyEndNew = extractDirtyStart;
			}
		}
		extractDirtyDelta += after - before;
	}

	private void clearExtractDirty() {
		extractDirtyStart = -1;
		extractDirtyEndNew = -1;
		extractDirtyDelta = 0;
	}

	// snapExtractBoundary moves a window boundary off the middle of a
	// surrogate pair (the framework contract never splits one).
	private static int snapExtractBoundary(CharSequence s, int off) {
		if (off > 0 && off < s.length() && Character.isLowSurrogate(s.charAt(off))
				&& Character.isHighSurrogate(s.charAt(off - 1))) {
			return off - 1;
		}
		return off;
	}
	// Push reconciliation state (pre-rebrand tracker #1007). mBelluiBuffer and bellui's document can
	// disagree for three very different reasons, and only one of them may answer
	// with imm.restartInput() — a restart tears down the IME's session, and an IME
	// consults the editor state it cached at onStartInput before offering an
	// autocorrect or replacing a word, so restarting every keystroke breaks those
	// features outright (Gboard logged "startInput restarting=true" mid-word):
	//   1. bellui is LAGGING behind the IME's own edit. The IC mutates the buffer
	//      synchronously but forwards to bellui asynchronously (event queue), so a
	//      push — especially the per-frame one — can still carry pre-edit text. The
	//      buffer is already correct: drop the push, never restart. Detected by the
	//      push matching a RECENT PAST buffer state (recentStates).
	//   2. The IME's own edit round-tripped: bellui's text changed and now equals the
	//      buffer. Nothing to do but sync the selection. Never restart.
	//   3. bellui genuinely holds a different document — a programmatic SetText, undo,
	//      a TalkBack edit, or (the case a naive echo filter gets fatally wrong) a
	//      FOCUS SWITCH, where the push carries a wholly different editor's text.
	//      The buffer must be re-seeded and the IME must re-read: restartInput.
	// recentStates is a small ring of hash+length keys of past buffer states, and is
	// what separates case 1 from case 3: a lag echo is always a document the buffer
	// HAS held, while a focus switch never is. (Compose's updateState() compares its
	// own oldValue to newValue for the same purpose; it can, because the framework
	// is the single writer — here the buffer runs ahead of bellui, so past buffer
	// states are the equivalent signal.) Cheap keys rather than retained strings so
	// a large document is not copied per edit; a hash collision would drop one push,
	// which the next push corrects.
	//
	// Entries EXPIRE (pre-rebrand tracker #1023): "the buffer has held this document" is only evidence
	// of lag for a moment — the bellui echo of an IME edit lands within a frame
	// (measured 7 ms; bounded by the event-queue round-trip). An UNDO also returns
	// bellui to a past buffer state, but seconds later, and dropping that push
	// desyncs permanently: the per-repaint Sync is redundant-push-filtered, so no
	// retry ever comes, the buffer keeps the pre-undo document, and the IME's next
	// edit lands at bogus offsets (measured: select-all + type + undo×2 + type →
	// the character at position 0). An expired match falls through to case 3
	// (re-seed + restartInput) — exactly what an undo needs.
	// UI thread only (the IC callbacks and doSetKeyboardState both run there).
	private static final long RECENT_STATE_TTL_MS = 1000;
	private final long[] recentStates = new long[8];
	private final long[] recentStatesAtMs = new long[8];
	private int recentStatesAt = 0;

	private static long bufferStateKey(String t) {
		return ((long) t.hashCode() << 32) | (t.length() & 0xffffffffL);
	}

	// noteBufferState records the buffer's current content as a recent state, so a
	// later push carrying it is recognised as bellui lagging rather than as an
	// external change. Called after every mutation of mBelluiBuffer.
	private void noteBufferState() {
		if (mBelluiBuffer == null) {
			return;
		}
		recentStates[recentStatesAt] = bufferStateKey(mBelluiBuffer.toString());
		recentStatesAtMs[recentStatesAt] = android.os.SystemClock.uptimeMillis();
		recentStatesAt = (recentStatesAt + 1) % recentStates.length;
	}

	private boolean isRecentBufferState(String want) {
		long k = bufferStateKey(want);
		long now = android.os.SystemClock.uptimeMillis();
		for (int i = 0; i < recentStates.length; i++) {
			if (recentStates[i] == k && now - recentStatesAtMs[i] <= RECENT_STATE_TTL_MS) {
				return true;
			}
		}
		return false;
	}

	// clearRecentBufferStates drops the echo ring wholesale on an editor change
	// (pre-rebrand tracker #966): its entries describe the PREVIOUS field's buffer, and the new
	// field's seed push must never match one and be dropped as "bellui lagging"
	// (e.g. both fields empty within the TTL window).
	private void clearRecentBufferStates() {
		for (int i = 0; i < recentStates.length; i++) {
			recentStates[i] = 0;
			recentStatesAtMs[i] = 0;
		}
	}


	public GoNativeActivity() {
		super();
		goNativeActivity = this;
	}

	String getTmpdir() {
		return getCacheDir().getAbsolutePath();
	}

	void updateLayout() {
	    try {
            updateLayout(getWindow().getDecorView().getRootWindowInsets());
        } catch (java.lang.NoSuchMethodError e) {
    	    Rect insets = new Rect();
            getWindow().getDecorView().getWindowVisibleDisplayFrame(insets);

            View view = findViewById(android.R.id.content).getRootView();
            insetsChanged(insets.top, view.getHeight() - insets.height() - insets.top,
                insets.left, view.getWidth() - insets.width() - insets.left);
        }
    }

    // updateLayout reports the given insets to Go. It is also called with the
    // insets the window applies, because a keyboard that leaves an
    // edge-to-edge window does not resize it, so no layout change follows to
    // report that the inset is gone (#894).
    void updateLayout(WindowInsets insets) {
        if (insets == null) {
            return;
        }

        insetsChanged(insets.getSystemWindowInsetTop(), insets.getSystemWindowInsetBottom(),
            insets.getSystemWindowInsetLeft(), insets.getSystemWindowInsetRight());
        // The keyboard left the screen while the app still wanted it up:
        // the user closed it. Tell Go, so the next overlay change does not
        // raise it again; a tap on the field or a focus change does.
        if (android.os.Build.VERSION.SDK_INT >= 30) {
            // A page's keyboard is not the app's: its leaving is no user
            // closing the one an Entry asked for.
            boolean ime = insets.isVisible(WindowInsets.Type.ime()) && !webviewAnyPanelFocused();
            webviewTrace("activity insets: ime=" + ime + " was=" + imeWasVisible
                    + " keyboardUp=" + keyboardUp + " awaits=" + keyboardAwaitsFocus);
            if (imeWasVisible && !ime && keyboardUp) {
                keyboardUp = false;
                keyboardDismissed();
            }
            imeWasVisible = ime;
        }
    }

    // The edit menu of a text widget is Android's floating text toolbar
    // (#2034). bellui's own menu took the focus from the field, so the
    // keyboard went down while it was up, and it covered the text. The
    // toolbar is a window that takes no focus: mTextEdit keeps the keyboard,
    // and typing goes on. Its items are bellui's, picked by index.
    private ActionMode editMenuMode;

    // showMessage shows text in a dialog of Android's own, for when bellui can't
    // draw one (#2144).
    static void showMessage(final String text) {
        goNativeActivity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                if (goNativeActivity.isFinishing() || goNativeActivity.isDestroyed()) {
                    return; // a dialog needs its activity's window
                }
                // The activity's own theme is from before Android 3.
                int theme = Build.VERSION.SDK_INT >= 22 ? android.R.style.Theme_DeviceDefault_Dialog_Alert : 0;
                new AlertDialog.Builder(goNativeActivity, theme)
                        .setMessage(text)
                        .setPositiveButton(android.R.string.ok, null)
                        .show();
            }
        });
    }

    static void showEditMenu(final int menu, final String labels, final int x, final int y, final int w, final int h) {
        goNativeActivity.doShowEditMenu(menu, labels.split("\n", -1), new Rect(x, y, x + w, y + h));
    }

    static void hideEditMenu() {
        goNativeActivity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                if (goNativeActivity.editMenuMode != null) {
                    goNativeActivity.editMenuMode.finish();
                }
            }
        });
    }

    void doShowEditMenu(final int menu, final String[] labels, final Rect target) {
        runOnUiThread(new Runnable() {
            @Override
            public void run() {
                if (editMenuMode != null) {
                    editMenuMode.finish(); // reports the old menu closed
                }
                View anchor = getWindow().getDecorView();
                editMenuMode = anchor.startActionMode(new ActionMode.Callback2() {
                    @Override
                    public boolean onCreateActionMode(ActionMode mode, Menu m) {
                        for (int i = 0; i < labels.length; i++) {
                            m.add(Menu.NONE, i, i, labels[i]);
                        }
                        return true;
                    }

                    @Override
                    public boolean onPrepareActionMode(ActionMode mode, Menu m) {
                        return false;
                    }

                    @Override
                    public boolean onActionItemClicked(ActionMode mode, MenuItem item) {
                        editMenuAction(menu, item.getItemId());
                        mode.finish();
                        return true;
                    }

                    @Override
                    public void onDestroyActionMode(ActionMode mode) {
                        if (editMenuMode == mode) {
                            editMenuMode = null;
                        }
                        editMenuDismissed(menu);
                    }

                    // The toolbar goes above or below the whole selection,
                    // not over it. The decor view starts at the screen's
                    // corner, as bellui's canvas does.
                    @Override
                    public void onGetContentRect(ActionMode mode, View view, Rect outRect) {
                        outRect.set(target);
                    }
                }, ActionMode.TYPE_FLOATING);
                if (editMenuMode == null) {
                    editMenuDismissed(menu);
                }
            }
        });
    }

    static void showKeyboard(int keyboardType) {
        goNativeActivity.doShowKeyboard(keyboardType);
        // With no keyboard up, Back is not used up closing it.
        goNativeActivity.keyboardUp = keyboardType != READONLY_KEYBOARD_CODE;
    }

    void doShowKeyboard(final int keyboardType) {
        runOnUiThread(new Runnable() {
            @Override
            public void run() {
                int imeOptions = EditorInfo.IME_FLAG_NO_ENTER_ACTION;
                int inputType = DEFAULT_INPUT_TYPE;
                String keys = "";
                switch (keyboardType) {
                    case DEFAULT_KEYBOARD_CODE:
                        imeOptions = EditorInfo.IME_FLAG_NO_ENTER_ACTION;
                        break;
                    case SINGLELINE_KEYBOARD_CODE:
                        imeOptions = EditorInfo.IME_ACTION_DONE;
                        // NO_SUGGESTIONS intentionally dropped in pre-rebrand tracker #1006 Phase 4
                        // (see DEFAULT_INPUT_TYPE): autocorrect is now safe. The
                        // suggest flags mark it a prose field (pre-rebrand tracker #1007).
                        inputType = InputType.TYPE_CLASS_TEXT | TEXT_SUGGEST_FLAGS;
                        break;
                    case NUMBER_KEYBOARD_CODE:
                        imeOptions = EditorInfo.IME_ACTION_DONE;
                        // A single class only: OR-ing class bits onto a text
                        // class would spell a different class entirely.
                        inputType = InputType.TYPE_CLASS_NUMBER | InputType.TYPE_NUMBER_VARIATION_NORMAL;
                        keys = "0123456789.,-' "; // work around android bug where some number keys are blocked
                        break;
                    case PASSWORD_KEYBOARD_CODE:
                        imeOptions = EditorInfo.IME_ACTION_DONE;
                        inputType = InputType.TYPE_CLASS_TEXT
                                | InputType.TYPE_TEXT_VARIATION_PASSWORD;
                        break;
                    case KEYS_KEYBOARD_CODE:
                        // No text field: an IME facing TYPE_NULL sends key
                        // presses (sendKeyEvent) instead of composing and
                        // committing text, which only an editor can take. A
                        // non-editor gets its letters as keys (#666).
                        inputType = InputType.TYPE_NULL;
                        break;
                    case READONLY_KEYBOARD_CODE:
                        // TYPE_NULL here too, so no IME edits a text that
                        // cannot change, and onKeyPreIme sends the arrows to
                        // bellui.
                        inputType = InputType.TYPE_NULL;
                        break;
                    default:
                        Log.e("Bellui", "unknown keyboard type, use default");
                }
                imeOptions |= EditorInfo.IME_FLAG_NO_FULLSCREEN;
                final boolean wantKeyboard = keyboardType != READONLY_KEYBOARD_CODE;
                keyboardAwaitsFocus = wantKeyboard && webviewAnyPanelFocused();

                // Idempotence gate (pre-rebrand tracker #1016, pre-rebrand tracker #1006 Phase 5). doShowKeyboard is
                // called on EVERY focus or overlay change — canvas.go's
                // `OnFocus: d.handleKeyboard` and `overlayChanged()` — so a
                // selection-handles overlay appearing, or a re-focus of the
                // already-focused field, used to re-run the whole body below.
                // That is not free: setInputType on a focused View forces a
                // restartInput by itself and showSoftInput triggers
                // ATTACH_NEW_INPUT, so the IME session was restarted on any UI
                // churn (48 GoogleInputMethodService.onStartInput in one short
                // session, including mid-typing). An IME consults the editor
                // state it cached at onStartInput before offering an autocorrect
                // or replacing a word, so that churn throws away exactly the
                // cache pre-rebrand tracker #1007 depends on, and racing it against the a11y
                // reconcile's layout traversals (which make ViewRootImpl call
                // imm.checkFocus()) is the suspected source of the intermittent
                // mServedView=null under TalkBack — keyboard up, no served
                // editor, keystrokes discarded (pre-rebrand tracker #1005 Bug 1).
                //
                // So: when the IME is already up for this exact configuration
                // and the connection is HEALTHY, there is nothing to do —
                // return without touching the IME. Correctness rests on this
                // being the APPLIED state (mAppliedKeyboardType is written below
                // on the UI thread, and cleared by doHideKeyboard), never the
                // eagerly-set keyboardUp: a back-press dismissal runs
                // doHideKeyboard, so a later show still re-raises the keyboard.
                // A focus switch between two fields of the same type is
                // deliberately skipped too — the shadow is a document-less sink
                // (pre-rebrand tracker #1006 Phase 3), nothing about it is per-field except the
                // input type, and the document swap is handled by
                // setKeyboardState's re-seed + restartInput (pre-rebrand tracker #1007).
                //
                // isActive(mTextEdit) is the load-bearing half of "healthy": it
                // reports whether mTextEdit is the view the IME is actually
                // SERVING (IMM matches it against its served view), which is
                // exactly the state pre-rebrand tracker #1005 Bug 1 observes going wrong —
                // mServedView=null while the shadow is focused and mInputShown
                // is true, so the keyboard is up but keystrokes are discarded.
                // Gating on focus alone would skip the show in precisely that
                // state and make a dropped connection PERMANENT; gating on
                // isActive() instead makes a re-show the repair path for it, so
                // any focus/overlay change reconnects a lost IME rather than
                // restarting a healthy one.
                InputMethodManager m = (InputMethodManager) getSystemService(Context.INPUT_METHOD_SERVICE);
                // The keyboard must also be on screen, unless none is wanted: Back, or the keyboard's
                // own hide key, closes it without doHideKeyboard, leaving the
                // shadow focused and served, so a re-show after it (a tap on
                // the still-focused field) was skipped and the keyboard stayed
                // down (#806).
                if (mAppliedKeyboardType == keyboardType
                        && mAppliedInputType == inputType
                        && mAppliedImeOptions == imeOptions
                        && mTextEdit.getVisibility() == View.VISIBLE
                        && mTextEdit.isFocused()
                        && m.isActive(mTextEdit)
                        && imeShown() == wantKeyboard) {
                    return;
                }

                // Clear any stale composition state from a previous field: an IME
                // that abandoned composition without finishComposingText (e.g. on
                // a focus switch) would otherwise leave composing==true, wedging
                // the setKeyboardState push (which skips while composing) for the
                // new field. Deliberately below the gate: a redundant show must
                // not wipe an IN-FLIGHT composition (an overlay appearing
                // mid-CJK-composition would otherwise wedge every later push).
                composing = false;
                composingText = "";

                if (mAppliedImeOptions != imeOptions) {
                    mTextEdit.setImeOptions(imeOptions);
                }
                // setInputType on a focused View forces a restartInput, so only
                // ever call it when the value actually changes (pre-rebrand tracker #1016). It also
                // resets the key listener, hence the re-apply below it.
                if (mAppliedInputType != inputType) {
                    mTextEdit.setInputType(inputType);
                    if (!keys.isEmpty()) {
                        mTextEdit.setKeyListener(DigitsKeyListener.getInstance(keys));
                    }
                }

                mTextEdit.setOnEditorActionListener(new OnEditorActionListener() {
                    @Override
                    public boolean onEditorAction(TextView v, int actionId, KeyEvent event) {
                        if (actionId == EditorInfo.IME_ACTION_DONE) {
                            keyboardTyped("\n");
                        }
                        return false;
                    }
                });

                // The shadow EditText is a document-less IME sink: it does not
                // mirror the focused Bellui Entry (pre-rebrand tracker #1006 Phase 3 removed the pre-rebrand tracker #572
                // state push). bellui drives its buffer through setKeyboardState
                // and the IME edits it through BelluiInputConnection (Phase 4).
                mTextEdit.setVisibility(View.VISIBLE);
                mTextEdit.bringToFront();
                mTextEdit.requestFocus();

                // Off, this also stops the system raising the keyboard itself
                // for a focused editor, as it may when the window comes back.
                mTextEdit.setShowSoftInputOnFocus(wantKeyboard);
                if (wantKeyboard) {
                    m.showSoftInput(mTextEdit, 0);
                } else {
                    m.hideSoftInputFromWindow(mTextEdit.getWindowToken(), 0);
                }

                mAppliedKeyboardType = keyboardType;
                mAppliedInputType = inputType;
                mAppliedImeOptions = imeOptions;
            }
        });
    }

    // imeShown reports whether the soft keyboard is on screen. Before API 30
    // there is no reliable query, and it answers true, which keeps the show
    // gate as it was there.
    private boolean imeShown() {
        if (android.os.Build.VERSION.SDK_INT < 30) {
            return true;
        }
        WindowInsets insets = getWindow().getDecorView().getRootWindowInsets();
        return insets == null || insets.isVisible(WindowInsets.Type.ime());
    }

    static void hideKeyboard() {
        goNativeActivity.doHideKeyboard();
        goNativeActivity.keyboardUp = false;
    }

    // raiseAwaitedKeyboard shows the keyboard that waited for this window's
    // focus. UI thread only.
    private void raiseAwaitedKeyboard() {
        if (!keyboardAwaitsFocus) {
            return;
        }
        // Posted: the input method takes a request from this window only after
        // the focus change now being handled has reached it.
        mTextEdit.post(new Runnable() {
            @Override
            public void run() {
                if (!keyboardAwaitsFocus || webviewAnyPanelFocused()) {
                    return; // given up, or the page has the focus again
                }
                keyboardAwaitsFocus = false;
                keyboardUp = true;
                mTextEdit.requestFocus();
                InputMethodManager imm = (InputMethodManager)
                        getSystemService(Context.INPUT_METHOD_SERVICE);
                boolean accepted = imm.showSoftInput(mTextEdit, 0);
                webviewTrace("awaited keyboard: showSoftInput accepted=" + accepted);
            }
        });
        // The page's keyboard may have stayed on screen and become the app's,
        // and then no insets come to say it is up. Without that, updateLayout
        // doesn't see the user close it, and the next overlay change raises it
        // again. Read once the change is over, as the page's own keyboard may
        // still be leaving now.
        mTextEdit.postDelayed(new Runnable() {
            @Override
            public void run() {
                if (keyboardUp && Build.VERSION.SDK_INT >= 30 && !webviewAnyPanelFocused()) {
                    imeWasVisible = imeShown();
                }
            }
        }, 500);
    }

    void doHideKeyboard() {
        // InputMethodManager is driven from the UI thread only: calling
        // hideSoftInputFromWindow from the JNI-attached caller thread entered
        // IMM's internal locking off-thread, one edge of the field-switch
        // deadlock under a TalkBack activate dispatch (pre-rebrand tracker #973).
        runOnUiThread(new Runnable() {
            @Override
            public void run() {
                keyboardAwaitsFocus = false;
                // While a webview panel holds the keyboard, this hide is not
                // ours to make: the driver decides for bellui's own entries
                // only, and stomping the web view's IME made the keyboard
                // vanish mid-typing (#76). The panel gives the keyboard back
                // through the focus bridge, which flips it non-focusable.
                if (webviewAnyPanelFocused()) {
                    return;
                }
                composing = false;
                composingText = "";
                // The applied-state cache is what doShowKeyboard's idempotence
                // gate tests (pre-rebrand tracker #1016); clearing it here is what makes a later
                // show re-raise the keyboard rather than skip as redundant —
                // including the back-press dismissal, which hides the keyboard
                // while the bellui field stays focused, so the next show carries
                // an unchanged keyboard type. mAppliedInputType/ImeOptions are
                // deliberately NOT cleared: they track what is actually set on
                // the View, which hiding does not change, so the next show can
                // still skip a needless setInputType (= a needless restartInput).
                mAppliedKeyboardType = NO_KEYBOARD_CODE;
                InputMethodManager imm = (InputMethodManager) getSystemService(Context.INPUT_METHOD_SERVICE);
                View view = findViewById(android.R.id.content).getRootView();
                imm.hideSoftInputFromWindow(view.getWindowToken(), 0);
                mTextEdit.setVisibility(View.GONE);
            }
        });
    }

    // setKeyboardState is called from Go (pre-rebrand tracker #1006 Phase 4) with the focused bellui
    // editor's flat text and selection (rune offsets). It mirrors that state into
    // the bellui-owned IME buffer and notifies the IMM, so the soft keyboard's
    // InputConnection always reads bellui's real document + caret. Skipped only
    // while a BELLUI-SIDE PREEDIT is active (composing == true) — bellui's committed
    // text excludes the in-flight preedit and would clobber it. A region-recompose
    // span over committed text does NOT block the push (pre-rebrand tracker #1021): bellui == buffer
    // then, and the selection report is exactly what lets the IME notice the
    // caret left its span and finish composing on its own.
    //
    // Three-way, in strict order of how disruptive the answer is (pre-rebrand tracker #1007) — see the
    // recentStates comment for the full reasoning:
    //   1. the push carries a RECENT PAST buffer state → bellui is lagging behind an
    //      IME edit already in the buffer: drop it, never restart;
    //   2. the push matches the buffer → at most an updateSelection, never a
    //      restart, so the IME keeps its session and any composing region;
    //   3. otherwise bellui genuinely holds a different document (SetText, undo,
    //      TalkBack, or a FOCUS SWITCH to another field): re-seed the buffer, remove
    //      the composing span (so the IME can never spontaneously recompose
    //      committed text — the pre-rebrand tracker #966 replication) and restartInput so it re-reads.
    // Case 3 used to swallow case 1, restarting the IME every keystroke; a naive
    // echo filter instead swallows case 3, leaving the buffer on the previous
    // field's document so every edit lands at a bogus offset.
    //
    // A push arriving with mEditorChanged armed (keyboardEditorChanged, pre-rebrand tracker #966) is
    // the NEW field's seed and bypasses all three: filters describing the
    // previous field must not judge it, and it must restartInput even when the
    // text coincidentally matches (two empty fields) so the IME session — and
    // any word it was composing in the previous field — ends at the boundary.
    // systemBarIconsDark is the last setSystemBarIcons, or null before the first. It
    // is static for the activity that replaces this one while the process lives on.
    private static volatile Boolean systemBarIconsDark;

    static void setSystemBarIcons(boolean dark) {
        systemBarIconsDark = dark;
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                activity.applySystemBarIcons();
            }
        });
    }

    // applySystemBarIcons has the system draw its status and navigation bar icons
    // dark or light, as Go asked for the theme's background (#2366). The status
    // bar has had the choice since API 23 and the navigation bar since 26.
    private void applySystemBarIcons() {
        Boolean dark = systemBarIconsDark;
        if (dark == null || Build.VERSION.SDK_INT < 23) {
            return;
        }
        View decor = getWindow().getDecorView();
        if (Build.VERSION.SDK_INT >= 30) {
            WindowInsetsController bars = decor.getWindowInsetsController();
            if (bars != null) {
                int light = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                        | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
                bars.setSystemBarsAppearance(dark ? light : 0, light);
            }
            return;
        }
        int light = View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR;
        if (Build.VERSION.SDK_INT >= 26) {
            light |= View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
        }
        int flags = decor.getSystemUiVisibility();
        decor.setSystemUiVisibility(dark ? flags | light : flags & ~light);
    }

    static void setKeyboardState(String text, int selStart, int selEnd) {
        if (goNativeActivity == null) {
            return;
        }
        goNativeActivity.doSetKeyboardState(text, selStart, selEnd);
    }

    // keyboardEditorChanged is called from Go (via the ordered keyboard-op queue,
    // between the show and the seed push) when the BOUND EDITOR'S IDENTITY
    // changes — focus moved to a different bellui field (pre-rebrand tracker #966). Every piece of IME
    // session state held here belongs to the previous field: the bellui-side
    // composing mirror (Gboard composes ordinary Latin words, so composing is
    // routinely true mid-word — and doShowKeyboard's idempotence gate skips
    // same-type focus switches WITHOUT clearing it), and the recent-buffer-state
    // echo ring, which would let the new field's seed be dropped as "bellui
    // lagging". Reset both and arm mEditorChanged so the seed push restarts the
    // IME session unconditionally. Without this, one Gboard editing session
    // spanned fields: its composing word followed the focus into the next field,
    // recompose cycles replayed the concatenated buffer at misaligned offsets,
    // and a password's mask and plaintext sprayed into sibling fields.
    static void keyboardEditorChanged() {
        if (goNativeActivity == null) {
            return;
        }
        goNativeActivity.doEditorChanged();
    }

    void doEditorChanged() {
        runOnUiThread(new Runnable() {
            @Override
            public void run() {
                // While a webview panel holds the keyboard, this hide is not
                // ours to make: the driver decides for bellui's own entries
                // only, and stomping the web view's IME made the keyboard
                // vanish mid-typing (#76). The panel gives the keyboard back
                // through the focus bridge, which flips it non-focusable.
                if (webviewAnyPanelFocused()) {
                    return;
                }
                composing = false;
                composingText = "";
                clearRecentBufferStates();
                mEditorChanged = true;
            }
        });
    }

    void doSetKeyboardState(final String text, final int selStart, final int selEnd) {
        runOnUiThread(new Runnable() {
            @Override
            public void run() {
                if (mBelluiBuffer == null) {
                    return;
                }
                // An armed editor change (pre-rebrand tracker #966) makes this push the NEW field's
                // seed: skip every filter below (their state was reset with the
                // previous field's session) and reseed + restartInput even when
                // text and selection look unchanged — the IME session itself
                // must end so nothing composed in the previous field can ever
                // be recomposed into this one.
                boolean editorChanged = mEditorChanged;
                mEditorChanged = false;
                if (editorChanged) {
                    // doEditorChanged already cleared the composing mirror, but
                    // the OLD session's IME can interleave a setComposingText on
                    // the UI thread between that runnable and this one — clear
                    // again so the flag can never describe the previous field
                    // past its restart.
                    composing = false;
                    composingText = "";
                }
                String want = text != null ? text : "";
                if (!editorChanged && composing) {
                    // During an active bellui preedit the buffer holds the
                    // preedit but bellui's document does not: the echo of each
                    // composing keystroke arrives as a document equal to the
                    // buffer MINUS the composing span. Skip those echoes (the
                    // old blanket skip), but let a genuinely different
                    // document through — an out-of-band change like undo/redo
                    // from the accessibility actions menu (pre-rebrand tracker #1034). Falling
                    // through converges: the composing mirror is cleared and
                    // the 3-way reseeds + restartInput, which makes the IME
                    // abandon its composition and re-read.
                    int cs = BaseInputConnection.getComposingSpanStart(mBelluiBuffer);
                    int ce = BaseInputConnection.getComposingSpanEnd(mBelluiBuffer);
                    String bufText = mBelluiBuffer.toString();
                    String sansPreedit = bufText;
                    if (cs >= 0 && ce >= 0 && cs <= ce && ce <= bufText.length()) {
                        sansPreedit = bufText.substring(0, cs) + bufText.substring(ce);
                    }
                    if (want.equals(sansPreedit) || want.equals(bufText)) {
                        return; // composing echo — never disturb the session
                    }
                    composing = false;
                    composingText = "";
                }
                // Selection arrives as rune (code-point) offsets; the buffer is
                // UTF-16.
                int s16 = a11yUtf16FromRune(want, Math.max(0, selStart));
                int e16 = a11yUtf16FromRune(want, Math.max(0, selEnd));
                if (s16 > e16) { int t = s16; s16 = e16; e16 = t; }
                boolean sameText = mBelluiBuffer.toString().equals(want);
                boolean sameSel = Selection.getSelectionStart(mBelluiBuffer) == s16
                        && Selection.getSelectionEnd(mBelluiBuffer) == e16;

                // Case 1: bellui is lagging — this push is a document the buffer has
                // already moved past. Never clobber or restart on it.
                if (!editorChanged && !sameText && isRecentBufferState(want)) {
                    return;
                }

                if (!editorChanged && sameText) {
                    if (sameSel) {
                        return; // strict no-op — no spurious IMM notification
                    }
                    // Selection-only move: report it WITHOUT restarting input, so
                    // the IME keeps its session (and any composing region).
                    Selection.setSelection(mBelluiBuffer, s16, e16);
                    InputMethodManager immSel = (InputMethodManager)
                            getSystemService(Context.INPUT_METHOD_SERVICE);
                    if (immSel != null) {
                        immSel.updateSelection(mTextEdit, s16, e16,
                                BaseInputConnection.getComposingSpanStart(mBelluiBuffer),
                                BaseInputConnection.getComposingSpanEnd(mBelluiBuffer));
                    }
                    return;
                }

                // Case 3: a genuinely different document — SetText, undo, a
                // TalkBack edit, or a focus switch to another field. Re-seed.
                mBelluiBuffer.replace(0, mBelluiBuffer.length(), want);
                // Drop any stale composing span before repositioning the caret so
                // the IME resyncs against committed text with no preedit (pre-rebrand tracker #966).
                BaseInputConnection.removeComposingSpans(mBelluiBuffer);
                Selection.setSelection(mBelluiBuffer, s16, e16);

                noteBufferState();
                InputMethodManager imm = (InputMethodManager)
                        getSystemService(Context.INPUT_METHOD_SERVICE);
                if (imm != null) {
                    imm.restartInput(mTextEdit);
                }
            }
        });
    }

    static void showFileOpen(String mimes) {
        goNativeActivity.doShowFileOpen(mimes, false);
    }

    static void showFileOpenMulti(String mimes) {
        goNativeActivity.doShowFileOpen(mimes, true);
    }

    void doShowFileOpen(String mimes, boolean multi) {
        Intent intent = new Intent(Intent.ACTION_OPEN_DOCUMENT);
        if ("application/x-directory".equals(mimes) && Build.VERSION.SDK_INT >= Build.VERSION_CODES.LOLLIPOP) {
            intent = new Intent(Intent.ACTION_OPEN_DOCUMENT_TREE); // ask for a directory picker if OS supports it
            // Write as well as read, so the app can scaffold into the folder it
            // was given, and persistable so the grant can outlive the process —
            // takePersistableUriPermission can only take flags the request
            // asked for, and without this every pick is single-use (#303).
            intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION
                    | Intent.FLAG_GRANT_WRITE_URI_PERMISSION
                    | Intent.FLAG_GRANT_PERSISTABLE_URI_PERMISSION);
            // Launched directly, not through Intent.createChooser: there is one
            // system picker for a tree request, so the chooser adds a step and
            // an extra Intent for the grant flags to survive.
            startActivityForResult(intent, FILE_OPEN_FOLDER_CODE);
            return;
        } else if (mimes.contains("|") && Build.VERSION.SDK_INT >= Build.VERSION_CODES.KITKAT) {
            intent.setType("*/*");
            intent.putExtra(Intent.EXTRA_MIME_TYPES, mimes.split("\\|"));
            intent.addCategory(Intent.CATEGORY_OPENABLE);
        } else {
            intent.setType(mimes);
            intent.addCategory(Intent.CATEGORY_OPENABLE);
        }
        if (multi) {
            intent.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true);
        }
        startActivityForResult(Intent.createChooser(intent, "Open File"),
                multi ? FILE_OPEN_MULTI_CODE : FILE_OPEN_CODE);
    }

    static void showFileSave(String mimes, String filename) {
        goNativeActivity.doShowFileSave(mimes, filename);
    }

    void doShowFileSave(String mimes, String filename) {
        Intent intent = new Intent(Intent.ACTION_CREATE_DOCUMENT);
        if (mimes.contains("|") && Build.VERSION.SDK_INT >= Build.VERSION_CODES.KITKAT) {
            intent.setType("*/*");
            intent.putExtra(Intent.EXTRA_MIME_TYPES, mimes.split("\\|"));
        } else {
            intent.setType(mimes);
        }
        intent.putExtra(Intent.EXTRA_TITLE, filename);
        intent.addCategory(Intent.CATEGORY_OPENABLE);
        startActivityForResult(Intent.createChooser(intent, "Save File"), FILE_SAVE_CODE);
    }

    // doShareFile hands a local file to the Android share sheet (ACTION_SEND) as
    // a content:// URI vended by BelluiFileProvider, granting the receiving app
    // temporary read access (pre-rebrand tracker #711). Called from the app JNI (app package) via
    // the ctx object's class; Go has already copied the file into the provider's
    // share directory (cacheDir/belluishare), so path is that copy.
    void doShareFile(String path, String mime) {
        try {
            java.io.File file = new java.io.File(path);
            String authority = getPackageName() + ".fileprovider";
            Uri uri = BelluiFileProvider.uriForFile(authority, file);

            Intent intent = new Intent(Intent.ACTION_SEND);
            intent.setType(mime == null || mime.isEmpty() ? "application/octet-stream" : mime);
            intent.putExtra(Intent.EXTRA_STREAM, uri);
            intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
            startActivity(Intent.createChooser(intent, null));
        } catch (Exception e) {
            Log.e("Bellui", "shareFile failed", e);
        }
    }

    // doSetClipboardImage places the PNG at path on the system clipboard as an
    // image/png content:// URI, vended through BelluiFileProvider (pre-rebrand tracker #580). The
    // ClipDescription MIME is set explicitly so pasting apps recognise it as an
    // image (the provider's getType is generic).
    void doSetClipboardImage(String path) {
        try {
            java.io.File file = new java.io.File(path);
            String authority = getPackageName() + ".fileprovider";
            Uri uri = BelluiFileProvider.uriForFile(authority, file);

            android.content.ClipData clip = new android.content.ClipData(
                new android.content.ClipDescription("image", new String[]{"image/png"}),
                new android.content.ClipData.Item(uri));
            android.content.ClipboardManager cm =
                (android.content.ClipboardManager) getSystemService(android.content.Context.CLIPBOARD_SERVICE);
            cm.setPrimaryClip(clip);
        } catch (Exception e) {
            Log.e("Bellui", "setClipboardImage failed", e);
        }
    }

    // doSetClipboardFlavors places every present flavor on the system clipboard
    // in one transaction (pre-rebrand tracker #1142): a single ClipData.Item natively carries
    // text + HTML + an image content:// URI (vended through BelluiFileProvider
    // like doSetClipboardImage), and the ClipDescription lists each present
    // MIME. Null arguments mark a flavor absent; an all-absent call clears.
    void doSetClipboardFlavors(String text, String html, String imagePath) {
        try {
            android.content.ClipboardManager cm =
                (android.content.ClipboardManager) getSystemService(android.content.Context.CLIPBOARD_SERVICE);
            if (cm == null) {
                return;
            }
            if (text == null && html == null && imagePath == null) {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
                    cm.clearPrimaryClip();
                } else {
                    cm.setPrimaryClip(android.content.ClipData.newPlainText("", ""));
                }
                return;
            }

            java.util.ArrayList<String> mimes = new java.util.ArrayList<String>();
            if (text != null) {
                mimes.add(android.content.ClipDescription.MIMETYPE_TEXT_PLAIN);
            }
            if (html != null) {
                mimes.add(android.content.ClipDescription.MIMETYPE_TEXT_HTML);
            }
            Uri uri = null;
            if (imagePath != null) {
                java.io.File file = new java.io.File(imagePath);
                String authority = getPackageName() + ".fileprovider";
                uri = BelluiFileProvider.uriForFile(authority, file);
                mimes.add("image/png");
            }

            // An HTML item structurally requires the text slot; an empty string
            // stands in when no text flavor was set.
            android.content.ClipData.Item item = new android.content.ClipData.Item(
                text != null ? text : "", html, null, uri);
            android.content.ClipData clip = new android.content.ClipData(
                new android.content.ClipDescription("bellui", mimes.toArray(new String[0])),
                item);
            cm.setPrimaryClip(clip);
        } catch (Exception e) {
            Log.e("Bellui", "setClipboardFlavors failed", e);
        }
    }

    // doGetClipboardImage returns the path to a PNG temp file re-encoded from the
    // clipboard's image URI, or null when the clipboard holds no image (pre-rebrand tracker #580).
    // The image MIME is checked against the ClipDescription (not the provider's
    // getType) so it works for both our own and other apps' image clips.
    String doGetClipboardImage() {
        try {
            android.content.ClipboardManager cm =
                (android.content.ClipboardManager) getSystemService(android.content.Context.CLIPBOARD_SERVICE);
            if (cm == null) {
                return null;
            }
            android.content.ClipData clip = cm.getPrimaryClip();
            if (clip == null || clip.getItemCount() == 0) {
                return null;
            }
            if (clip.getDescription() == null || !clip.getDescription().hasMimeType("image/*")) {
                return null;
            }
            Uri uri = clip.getItemAt(0).getUri();
            if (uri == null) {
                return null;
            }
            java.io.InputStream in = getContentResolver().openInputStream(uri);
            if (in == null) {
                return null;
            }
            android.graphics.Bitmap bmp = android.graphics.BitmapFactory.decodeStream(in);
            in.close();
            if (bmp == null) {
                return null;
            }
            java.io.File out = new java.io.File(getCacheDir(), "bellui-clip-in.png");
            java.io.FileOutputStream fos = new java.io.FileOutputStream(out);
            bmp.compress(android.graphics.Bitmap.CompressFormat.PNG, 100, fos);
            fos.close();
            return out.getAbsolutePath();
        } catch (Exception e) {
            Log.e("Bellui", "getClipboardImage failed", e);
            return null;
        }
    }

    // handleIntent inspects a launch or new intent for an "open with" payload —
    // a VIEW/EDIT data Uri (file association or custom URL scheme / deep link) —
    // and forwards it to Go via openIntent (pre-rebrand tracker #622). Plain launcher (MAIN)
    // intents carry no data and are ignored.
    private void handleIntent(Intent intent) {
        if (intent == null) {
            return;
        }
        String action = intent.getAction();
        if (!Intent.ACTION_VIEW.equals(action) && !Intent.ACTION_EDIT.equals(action)) {
            return;
        }
        Uri data = intent.getData();
        if (data == null) {
            return;
        }
        // The answer of a web sign-in the auth package is waiting for is its,
        // not the app's (#1776).
        if (authWebTakeReturn(data)) {
            return;
        }
        openIntent(data.toString());
    }

    // handleNotifyIntent inspects a launch or new intent for a rich-notification
    // activation payload — the token + action index a bellui notification's
    // PendingIntent carries (pre-rebrand tracker #723) — and forwards it to Go. A body tap uses
    // action -1; an action button uses its 0-based index. Non-notification
    // intents carry no bellui_notify_token extra and are ignored.
    private void handleNotifyIntent(Intent intent) {
        if (intent == null || !intent.hasExtra("bellui_notify_token")) {
            return;
        }
        long token = intent.getLongExtra("bellui_notify_token", 0);
        int action = intent.getIntExtra("bellui_notify_action", -1);
        notificationActivated(token, action);
    }
	static int getRune(int deviceId, int keyCode, int metaState) {
		try {
			int rune = KeyCharacterMap.load(deviceId).get(keyCode, metaState);
			if (rune == 0) {
				return -1;
			}
			return rune;
		} catch (KeyCharacterMap.UnavailableException e) {
			return -1;
		} catch (Exception e) {
			Log.e("Bellui", "exception reading KeyCharacterMap", e);
			return -1;
		}
	}

	private void load() {
		// Interestingly, NativeActivity uses a different method
		// to find native code to execute, avoiding
		// System.loadLibrary. The result is Java methods
		// implemented in C with JNIEXPORT (and JNI_OnLoad) are not
		// available unless an explicit call to System.loadLibrary
		// is done. So we do it here, borrowing the name of the
		// library from the same AndroidManifest.xml metadata used
		// by NativeActivity.
		try {
			ActivityInfo ai = getPackageManager().getActivityInfo(
					getIntent().getComponent(), PackageManager.GET_META_DATA);
			if (ai.metaData == null) {
				Log.e("Bellui", "loadLibrary: no manifest metadata found");
				return;
			}
			String libName = ai.metaData.getString("android.app.lib_name");
			System.loadLibrary(libName);
		} catch (Exception e) {
			Log.e("Bellui", "loadLibrary failed", e);
		}
	}

	@Override
	public void onCreate(Bundle savedInstanceState) {
		load();
		super.onCreate(savedInstanceState);
		setupEntry();
		if (mA11yContainer != null) {
			// Go sets this up once per bellui window, which outlives the
			// activity when Back destroys it and the process lives on (#2293).
			doSetupAccessibility();
		}
		updateTheme(getResources().getConfiguration());
		applySystemBarIcons();

		View view = findViewById(android.R.id.content).getRootView();
		view.addOnLayoutChangeListener(new View.OnLayoutChangeListener() {
			public void onLayoutChange (View v, int left, int top, int right, int bottom,
			                            int oldLeft, int oldTop, int oldRight, int oldBottom) {
				GoNativeActivity.this.updateLayout();
			}
		});
		if (Build.VERSION.SDK_INT >= 23) {
			view.setOnApplyWindowInsetsListener(new View.OnApplyWindowInsetsListener() {
				public WindowInsets onApplyWindowInsets(View v, WindowInsets insets) {
					// The decor view still applies them itself; this only listens.
					WindowInsets applied = v.onApplyWindowInsets(insets);
					GoNativeActivity.this.updateLayout(insets);
					return applied;
				}
			});
		}

		// Deliver a launch "open with" payload (file association / deep link).
		// The native library is loaded above, so openIntent is safe to call; the
		// Go side buffers it until the app registers a handler (pre-rebrand tracker #622).
		// Only on a fresh start: an activity re-created for a configuration
		// change, or restored after its process was killed, still holds the
		// intent it was last given (onNewIntent's setIntent), and handling it
		// again opened the same link, or ran the same notification action, a
		// second time (#1786).
		if (savedInstanceState == null) {
			handleIntent(getIntent());
			// A launch from tapping a rich notification (pre-rebrand tracker #723).
			handleNotifyIntent(getIntent());
		}

		if (Build.VERSION.SDK_INT >= 33) {
			BackCallback.register(this);
		}
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        // An already-running app was handed a new "open with" payload or a
        // rich-notification tap/action (pre-rebrand tracker #622, pre-rebrand tracker #723).
        setIntent(intent);
        handleIntent(intent);
        handleNotifyIntent(intent);
    }

    @Override
    protected void onPause() {
        super.onPause();
        authWebNotePause();
    }

    @Override
    protected void onResume() {
        super.onResume();
        authWebNoteResume();
    }

    // Recent Android reports memory pressure here, not to NativeActivity's
    // onLowMemory: Go decides which levels give its memory back (#1980).
    // A bellui library older than v1.17.1 has no trimMemory, and Android 14
    // calls this each time the app leaves the screen: without the catch,
    // such an app would crash there (#1992). The bellui command refuses to
    // package that mix; the catch covers an APK made another way.
    @Override
    public void onTrimMemory(int level) {
        super.onTrimMemory(level);
        try {
            trimMemory(level);
        } catch (UnsatisfiedLinkError e) {
            Log.w("Bellui", "onTrimMemory: this app's bellui library has no trimMemory (#1992): " + e);
        }
    }

    private void setupEntry() {
        runOnUiThread(new Runnable() {
            @Override
            public void run() {
                // The bellui-owned flat buffer the IME edits through (pre-rebrand tracker #1006
                // Phase 4). bellui drives its content/selection; it is never read
                // back out as document truth.
                mBelluiBuffer = new SpannableStringBuilder();
                Selection.setSelection(mBelluiBuffer, 0);
                // Dirty-region tracking for partial extracted-text updates
                // (pre-rebrand tracker #1009): a full-range INCLUSIVE_INCLUSIVE TextWatcher span
                // fires for every text mutation of the buffer, whatever path
                // made it — the same mechanism TextView's ChangeWatcher uses.
                mBelluiBuffer.setSpan(new TextWatcher() {
                    @Override
                    public void beforeTextChanged(CharSequence s, int start, int count, int after) {
                    }

                    @Override
                    public void onTextChanged(CharSequence s, int start, int before, int count) {
                        noteExtractDirty(start, before, count);
                    }

                    @Override
                    public void afterTextChanged(Editable s) {
                    }
                }, 0, mBelluiBuffer.length(), Spanned.SPAN_INCLUSIVE_INCLUSIVE);
                mTextEdit = new EditText(goNativeActivity) {
                    @Override
                    public boolean onKeyPreIme(int keyCode, KeyEvent event) {
                        // Intercept hardware-keyboard shortcut combinations
                        // (Ctrl/Alt/Meta + key) BEFORE the IME sees them and route
                        // them straight to bellui's shortcut path (pre-rebrand tracker #1077). This is the
                        // pre-IME hook — the point Flutter routes hardware keys
                        // through its own framework rather than letting the IME claim
                        // them. Gboard, handed a Ctrl+Z, runs its OWN undo through
                        // the InputConnection (a bouncing dance of setSelection +
                        // empty commitText "ghost" ops, and its transaction log grows
                        // while the field sits idle) instead of forwarding the key —
                        // so bellui's undo never fired cleanly and a single undo took
                        // many caret-bouncing presses (pre-rebrand tracker #1098). Consuming the combo
                        // here keeps Gboard from ever seeing it, so each Ctrl+Z is
                        // one clean ShortcutUndo. getUnicodeChar()==0 is the shortcut
                        // signature (Ctrl+Z/A/C/V/X, …); a printable combo such as
                        // AltGr+e (é) carries a non-zero char and must still reach
                        // the IME, so it is left alone. Bare modifier keys pass
                        // through; both directions of a real shortcut are consumed so
                        // no stray key-up leaks to the IME.
                        int meta = event.getMetaState();
                        if ((meta & (KeyEvent.META_CTRL_ON | KeyEvent.META_ALT_ON | KeyEvent.META_META_ON)) != 0
                                && !KeyEvent.isModifierKey(keyCode)
                                && event.getUnicodeChar() == 0) {
                            if (event.getAction() == KeyEvent.ACTION_DOWN) {
                                keyboardShortcut(keyCode, meta);
                            }
                            return true;
                        }
                        // A widget that takes keys but no text gets the keys
                        // keyboard (TYPE_NULL): no input connection edits, so a
                        // hardware key reaches this EditText itself, which used
                        // the arrows to move its own empty caret and Forward-Delete
                        // on its own empty text. They never reached bellui, while
                        // Return, Escape, Backspace, Tab, Page Up/Down and letters
                        // did (#805, measured on the OPPO tablet). Route those keys
                        // to bellui instead, down presses only (auto-repeat
                        // included), and consume both directions.
                        if (getInputType() == InputType.TYPE_NULL) {
                            switch (keyCode) {
                                case KeyEvent.KEYCODE_DPAD_UP:
                                case KeyEvent.KEYCODE_DPAD_DOWN:
                                case KeyEvent.KEYCODE_DPAD_LEFT:
                                case KeyEvent.KEYCODE_DPAD_RIGHT:
                                case KeyEvent.KEYCODE_MOVE_HOME:
                                case KeyEvent.KEYCODE_MOVE_END:
                                    if (event.getAction() == KeyEvent.ACTION_DOWN) {
                                        keyboardArrow(keyCode, event.getMetaState());
                                    }
                                    return true;
                                case KeyEvent.KEYCODE_FORWARD_DEL:
                                    if (event.getAction() == KeyEvent.ACTION_DOWN) {
                                        keyboardShortcut(keyCode, event.getMetaState());
                                    }
                                    return true;
                            }
                        }
                        return super.onKeyPreIme(keyCode, event);
                    }
                    // A modifier key pressed on a hardware keyboard comes here
                    // after the app has had it. TextView notes it in its own
                    // text and then reports that text's caret to the keyboard
                    // app: 0, since this view's text is always empty. Gboard
                    // took that for a caret that had moved and ended the accent
                    // it was composing, so Shift+6 then o typed "ˆo" (#2026).
                    @Override
                    public boolean onKeyDown(int keyCode, KeyEvent event) {
                        return !KeyEvent.isModifierKey(keyCode) && super.onKeyDown(keyCode, event);
                    }
                    @Override
                    public boolean onKeyUp(int keyCode, KeyEvent event) {
                        return !KeyEvent.isModifierKey(keyCode) && super.onKeyUp(keyCode, event);
                    }
                    @Override
                    public InputConnection onCreateInputConnection(EditorInfo outAttrs) {
                        // Let EditText fill outAttrs (inputType / imeOptions / IME
                        // action) so the soft keyboard is the right type, but
                        // discard its EditableInputConnection: the IME must edit
                        // the bellui-owned buffer, not this View's TextView document
                        // (pre-rebrand tracker #1006 Phase 4). Seed the initial selection from the
                        // buffer so the IME opens on bellui's caret.
                        super.onCreateInputConnection(outAttrs);
                        int s = Math.max(0, Selection.getSelectionStart(mBelluiBuffer));
                        int e = Math.max(0, Selection.getSelectionEnd(mBelluiBuffer));
                        outAttrs.initialSelStart = Math.min(s, e);
                        outAttrs.initialSelEnd = Math.max(s, e);
                        // Seed the surrounding-text context the IME reads at
                        // connect (Compose does this via
                        // EditorInfoCompat.setInitialSurroundingText). Gboard uses
                        // it as a compose-mode trust signal (pre-rebrand tracker #1007). API 30+.
                        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
                            outAttrs.setInitialSurroundingText(mBelluiBuffer);
                        }
                        // Hardware keys are learned per keyboard app (#1974), and
                        // a field connects anew when the user switches to another.
                        String ime = android.provider.Settings.Secure.getString(
                                getContext().getContentResolver(),
                                android.provider.Settings.Secure.DEFAULT_INPUT_METHOD);
                        keyboardInputMethod(ime == null ? "" : ime);
                        return new BelluiInputConnection();
                    }
                };
                mTextEdit.setVisibility(View.GONE);
                mTextEdit.setInputType(DEFAULT_INPUT_TYPE);
                // The shadow EditText is the IME input sink only; the proxy-View
                // overlay is the sole accessibility surface. Left accessibility-
                // important, this visible+input-focused EditText makes TalkBack
                // couple accessibility focus to input focus — a11y focus snaps
                // back to the focused field's proxy after the user explores
                // another one (re-announcing it), so a double-tap never lands a
                // stable ACTION_CLICK on the newly explored field and the caret
                // cannot move (pre-rebrand tracker #945 device pass). Hide it from a11y.
                mTextEdit.setImportantForAccessibility(View.IMPORTANT_FOR_ACCESSIBILITY_NO);
                // Importance gates the TREE, not events: the shadow still
                // emits its own per-keystroke TYPE_VIEW_TEXT_CHANGED /
                // selection events (the visibility gate is isShown()), which
                // would race the proxy node's synthesized ones — the editable
                // text protocol (pre-rebrand tracker #974 option D) makes the proxy the single
                // event source, so swallow the shadow's entirely.
                mTextEdit.setAccessibilityDelegate(new View.AccessibilityDelegate() {
                    @Override
                    public void sendAccessibilityEvent(View host, int eventType) {
                        // swallowed: the proxy node is the event source
                    }
                    @Override
                    public void sendAccessibilityEventUnchecked(View host, AccessibilityEvent event) {
                        // swallowed: the proxy node is the event source
                    }
                });

                FrameLayout.LayoutParams mEditTextLayoutParams = new FrameLayout.LayoutParams(
                    FrameLayout.LayoutParams.WRAP_CONTENT, FrameLayout.LayoutParams.WRAP_CONTENT);
                mTextEdit.setLayoutParams(mEditTextLayoutParams);
                addContentView(mTextEdit, mEditTextLayoutParams);

                // The shadow's TextWatcher raw-delta echo (afterTextChanged ->
                // keyboardTyped/keyboardDelete, the pre-rebrand tracker #966 echo path) was removed
                // in pre-rebrand tracker #1006 Phase 3. The shadow no longer holds or reports the
                // bellui document: TalkBack editing flows through the option-D
                // proxy-node actions, and soft-keyboard typing is knowingly
                // stubbed until pre-rebrand tracker #1006 Phase 4 rebuilds a bellui-driven flat IME
                // transport that owns the composing region.
            }
        });
	}

	// composeCursor converts InputConnection.setComposingText's newCursorPosition
	// (which is RELATIVE: >0 is measured from the end of the composing text, <=0
	// from the start) into an absolute caret offset — in code points, matching
	// Bellui's rune-based cursor — within the composing text. TalkBack/Gboard send
	// the whole growing word as one composition with newCursorPosition=1 every
	// time; passing that 1 straight through pinned the caret at column 1 as the
	// preedit grew (the pre-rebrand tracker #572 stuck-caret bug). newCursorPosition=1 means "just
	// after the composing text", i.e. its end.
	private static int composeCursor(String text, int newCursorPosition) {
	    int len = text.codePointCount(0, text.length());
	    int cursor = newCursorPosition > 0 ? len + newCursorPosition - 1 : newCursorPosition;
	    if (cursor < 0) cursor = 0;
	    if (cursor > len) cursor = len;
	    return cursor;
	}

	// BelluiInputConnection is the bellui-driven flat IME transport (pre-rebrand tracker #1006 Phase 4),
	// modelled on Flutter's InputConnectionAdaptor. It is a BaseInputConnection
	// over the bellui-owned mBelluiBuffer (getEditable) rather than the host EditText's
	// TextView document, so:
	//   * the IME's context queries (getTextBeforeCursor / getExtractedText /
	//     getCursorCapsMode) and its composing-span / selection bookkeeping run
	//     against a buffer whose content and caret bellui drives (via
	//     setKeyboardState); and
	//   * every edit the IME makes is forwarded to bellui as a rune-offset op
	//     (keyboardReplace / keyboardComposing / keyboardComposeCommit /
	//     keyboardDelete) applied at the bellui caret through internal/textinput,
	//     then super mutates the buffer so its state stays coherent for the next
	//     IME query.
	// bellui owns the document and the composing region; nothing is ever read back
	// out of a native view as truth. The flat buffer serves Entry and RichEntry
	// identically (RichEntry projects a flat rune-offset view via AccessibleTexter).
	private final class BelluiInputConnection extends BaseInputConnection {
	    // Batch-edit nesting depth: selection is reported to the IME only when it
	    // returns to 0, so a multi-op batch (e.g. autocorrect's delete+commit)
	    // yields one settled updateSelection, not a mid-batch flicker.
	    private int batchDepth = 0;
	    // The key whose DOWN sendKeyEvent consumed, so its UP is consumed too. Handed
	    // to super, that UP reaches the native queue without its DOWN. processKey
	    // used to read an ACTION_UP as a press, so one soft Backspace deleted two
	    // characters on a non-editor's keyboard (#666). Since #793 the UP is a
	    // release, which bellui ignores, but a key is still delivered whole by one
	    // path: a DOWN handled here never leaves its UP to another.
	    private int consumedDownKey = KeyEvent.KEYCODE_UNKNOWN;
	    // Batch-edit coalescing (pre-rebrand tracker #1080, the correct redo of the reverted pre-rebrand tracker #1015).
	    // A TalkBack/IME batch that replaces text (Select-all then type → delete-all
	    // + commit inside one beginBatchEdit/endBatchEdit pair; autocorrect
	    // delete+commit; a suggestion-chip replaceText) must reach bellui as ONE
	    // gated, undo-recorded edit — one keyboardReplace, one undo step — not two
	    // steps with an empty document between them. batchBaseText snapshots the
	    // committed buffer at the outermost beginBatchEdit; while it is non-null
	    // (deferCommitted()) the per-op committed forwards are SKIPPED (super.*
	    // still mutates mBelluiBuffer), and endBatchEdit emits a single surrogate-safe
	    // diff of base→final. This is why the pre-rebrand tracker #1067 attempt doubled ordinary typing:
	    // Gboard wraps even a single-char commit in a batch, so forwarding per-op
	    // AND at the batch boundary fired twice — deferring the per-op forward is
	    // the fix. Composition is excluded: a fresh preedit mid-batch flushes the
	    // pending committed diff first (the iOS GoInputView model), then forwards
	    // compose events immediately (batchBaseText is cleared by the flush).
	    private String batchBaseText = null;
	    // Re-entrancy guard (pre-rebrand tracker #1080): BaseInputConnection.commitText/replaceText/
	    // deleteSurroundingText/setComposingText etc. internally wrap their Editable
	    // mutation in beginBatchEdit()/endBatchEdit(). Those dispatch virtually to
	    // OUR overrides, so super.* would trigger a spurious snapshot+flush and
	    // double-forward every edit (the pre-rebrand tracker #1067 regression). superEdit is raised
	    // around every super.* edit call; while it is non-zero the batch overrides
	    // only track depth and skip the snapshot/flush — coalescing keys off the
	    // IME's OWN outer beginBatchEdit/endBatchEdit only.
	    private int superEdit = 0;
	    // Extracted-text monitoring: when the IME requests getExtractedText with
	    // the MONITOR flag we remember its token and push updateExtractedText after
	    // every settled edit. Providing this is the trust signal that makes Gboard
	    // run predictive text — composing the current word (so a suggestion-strip
	    // pick REPLACES it) instead of committing char-by-char (where a chip pick
	    // could only insert). A real EditText's TextView does exactly this; our
	    // getEditable() is the bellui-owned buffer, not the View's text, so we drive
	    // the monitor ourselves.
	    private boolean monitorExtract = false;
	    private int extractToken = 0;
	    // The IME's own declared response cap (ExtractedTextRequest.hintMaxChars,
	    // 0 = unlimited), remembered from the monitor request so oversized
	    // monitor pushes degrade to a selection window instead of shipping a
	    // whole large document (pre-rebrand tracker #1009).
	    private int extractHint = 0;

	    BelluiInputConnection() {
	        super(mTextEdit, true);
	    }

	    @Override
	    public Editable getEditable() {
	        return mBelluiBuffer;
	    }

	    // deferCommitted reports whether committed-text forwarding should be held
	    // back and coalesced into the single endBatchEdit diff (pre-rebrand tracker #1080). True only
	    // while an outermost batch is open AND no composition has broken the
	    // accumulation (see flushBatchDiff / setComposingText).
	    private boolean deferCommitted() {
	        return batchBaseText != null;
	    }

	    // flushBatchDiff forwards the net change the batched super.* calls made to
	    // mBelluiBuffer since batchBaseText was snapshotted, as ONE keyboardReplace,
	    // then stops deferring. Called at the outermost endBatchEdit and before any
	    // composition/immediate op that must not be swallowed into the batch. The
	    // range is expressed against batchBaseText because bellui's committed document
	    // still equals it — every committed forward in the batch was deferred — so a
	    // single replace of base→final brings bellui to the final text in one undo
	    // step. Common prefix/suffix is computed in UTF-16 units with the same
	    // surrogate-pair guards the per-op paths use, so an astral edit is not split.
	    private void flushBatchDiff() {
	        String before = batchBaseText;
	        batchBaseText = null; // stop deferring regardless of the outcome below
	        if (before == null || mBelluiBuffer == null) {
	            return;
	        }
	        String after = mBelluiBuffer.toString();
	        if (before.equals(after)) {
	            return; // batch touched selection/composition only, no committed edit
	        }
	        int bLen = before.length(), aLen = after.length();
	        int p = 0, min = Math.min(bLen, aLen);
	        while (p < min && before.charAt(p) == after.charAt(p)) {
	            p++;
	        }
	        // Never split a surrogate pair at the prefix boundary.
	        if (p > 0 && p < bLen && p < aLen
	                && Character.isHighSurrogate(before.charAt(p - 1))
	                && (Character.isLowSurrogate(before.charAt(p))
	                        || Character.isLowSurrogate(after.charAt(p)))) {
	            p--;
	        }
	        int be = bLen, ae = aLen;
	        while (be > p && ae > p && before.charAt(be - 1) == after.charAt(ae - 1)) {
	            be--;
	            ae--;
	        }
	        // ...and not at the suffix boundary either.
	        if (be > p && be < bLen
	                && Character.isLowSurrogate(before.charAt(be))
	                && Character.isHighSurrogate(before.charAt(be - 1))) {
	            be++;
	            ae++;
	        }
	        keyboardReplace(a11yRuneFromUtf16(before, p), a11yRuneFromUtf16(before, be),
	                after.substring(p, ae));
	    }

	    // forwardReplace forwards a committed replace (rune offsets) to bellui,
	    // dropping a genuine no-op — an empty range AND empty text, which deletes
	    // nothing and inserts nothing. Gboard's hardware-Ctrl+Z undo does not reach
	    // the pre-rebrand tracker #1077 keyboardShortcut path: Gboard INTERCEPTS Ctrl+Z and drives its
	    // OWN undo through the InputConnection as setComposingRegion(caret,caret) +
	    // an empty commitText, which lands in commitText's region-recompose branch
	    // as keyboardReplace(caret,caret,"") once per press. Forwarding those
	    // recorded ghost undo steps in bellui (and bounced the caret) before the real
	    // deletions began (pre-rebrand tracker #1098). A real edit — non-empty range or non-empty text —
	    // always forwards, so nothing legitimate is dropped.
	    private void forwardReplace(int start, int end, String text) {
	        if (start == end && (text == null || text.isEmpty())) {
	            return;
	        }
	        keyboardReplace(start, end, text == null ? "" : text);
	    }

	    // afterEdit reports the buffer's post-edit selection + composing span to the
	    // IME (deferred until the outermost batch closes). Without this the IME's
	    // own editing-state cache drifts — it never receives updateSelection because
	    // our getEditable() is not the host EditText's TextView text, so the View's
	    // updateSelection machinery never runs — and a suggestion-strip pick then
	    // no-ops (it can't locate the word to replace). Flutter/Compose report the
	    // full editing state after every edit for the same reason.
	    private void afterEdit() {
	        // Record the post-edit buffer content so bellui's echo of the PRE-edit
	        // document is recognised as lag, not as an external change (pre-rebrand tracker #1007).
	        noteBufferState();
	        if (batchDepth == 0) {
	            updateImeSelection();
	        }
	    }

	    private void updateImeSelection() {
	        if (mBelluiBuffer == null) {
	            return;
	        }
	        InputMethodManager imm = (InputMethodManager)
	                getSystemService(Context.INPUT_METHOD_SERVICE);
	        if (imm == null) {
	            return;
	        }
	        int selS = Selection.getSelectionStart(mBelluiBuffer);
	        int selE = Selection.getSelectionEnd(mBelluiBuffer);
	        int compS = getComposingSpanStart(mBelluiBuffer);
	        int compE = getComposingSpanEnd(mBelluiBuffer);
	        imm.updateSelection(mTextEdit, selS, selE, compS, compE);
	        // Push the extracted-text delta only when the TEXT changed (pre-rebrand tracker #1009):
	        // a caret-only move already travelled in updateSelection above, and
	        // TextView's editor likewise reports extracts only on content change.
	        if (monitorExtract && extractDirtyStart >= 0) {
	            imm.updateExtractedText(mTextEdit, extractToken,
	                    buildExtractedText(extractHint, true));
	        }
	    }


	    // buildExtractedText serves the IME's editing-state cache (pre-rebrand tracker #1009).
	    // allowPartial (monitor pushes) reports only the dirty region as a
	    // partial update — partialStartOffset/partialEndOffset are the replaced
	    // range in the text the IME already holds, et.text the replacement — so
	    // a keystroke costs O(edit), not O(document), in both allocation and
	    // IPC (Entry/RichEntry back onto the textbuf rope and reach MBs; a
	    // whole-document push per key was a real per-key cost, and a binder
	    // transaction that size would fail outright). A direct request caps the
	    // response at the IME's own declared hintMaxChars with a window around
	    // the selection (et.startOffset carries the window origin, selection
	    // offsets are window-relative per TextView.setExtractedText's
	    // application of the struct); an oversized dirty region — a re-seed of
	    // a large document — degrades to that windowed form too rather than
	    // shipping the whole text. Serving any form resets the dirty region:
	    // the IME's cache is current again.
	    private ExtractedText buildExtractedText(int hintMaxChars, boolean allowPartial) {
	        ExtractedText et = new ExtractedText();
	        int len = mBelluiBuffer.length();
	        int selS = Math.max(0, Selection.getSelectionStart(mBelluiBuffer));
	        int selE = Math.max(0, Selection.getSelectionEnd(mBelluiBuffer));
	        et.flags = 0;
	        et.startOffset = 0;
	        et.selectionStart = selS;
	        et.selectionEnd = selE;
	        int dirtySize = extractDirtyEndNew - extractDirtyStart;
	        if (allowPartial && extractDirtyStart >= 0
	                && (hintMaxChars <= 0 || dirtySize <= hintMaxChars)) {
	            int s = Math.max(0, Math.min(extractDirtyStart, len));
	            int eNew = Math.max(s, Math.min(extractDirtyEndNew, len));
	            et.text = mBelluiBuffer.subSequence(s, eNew).toString();
	            et.partialStartOffset = s;
	            // The replaced range ends in the IME's OLD text: undo the net
	            // length change the dirty edits applied.
	            et.partialEndOffset = Math.max(s, eNew - extractDirtyDelta);
	        } else if (hintMaxChars > 0 && len > hintMaxChars) {
	            int selMin = Math.min(selS, selE), selMax = Math.max(selS, selE);
	            int wStart = selMin - Math.max(0, hintMaxChars - (selMax - selMin)) / 2;
	            wStart = Math.max(0, Math.min(wStart, len - hintMaxChars));
	            int wEnd = Math.min(len, wStart + hintMaxChars);
	            wStart = snapExtractBoundary(mBelluiBuffer, wStart);
	            wEnd = snapExtractBoundary(mBelluiBuffer, wEnd);
	            et.text = mBelluiBuffer.subSequence(wStart, wEnd).toString();
	            et.startOffset = wStart;
	            et.selectionStart = Math.max(0, Math.min(selS - wStart, wEnd - wStart));
	            et.selectionEnd = Math.max(0, Math.min(selE - wStart, wEnd - wStart));
	            et.partialStartOffset = -1;
	            et.partialEndOffset = -1;
	        } else {
	            et.text = mBelluiBuffer.toString();
	            et.partialStartOffset = -1; // whole-text update
	            et.partialEndOffset = -1;
	        }
	        clearExtractDirty();
	        return et;
	    }

	    @Override
	    public boolean setComposingText(CharSequence text, int newCursorPosition) {
	        if (composing) {
	            // An active bellui-side preedit: update it.
	            composingText = text.toString();
	            keyboardComposing(composingText, composeCursor(composingText, newCursorPosition));
	            superEdit++;
	            boolean r = super.setComposingText(text, newCursorPosition);
	            superEdit--;
	            afterEdit();
	            return r;
	        }
	        int cs = getComposingSpanStart(mBelluiBuffer);
	        int ce = getComposingSpanEnd(mBelluiBuffer);
	        if (cs >= 0 && ce >= 0) {
	            // Region recompose (see setComposingRegion): the marked text is
	            // COMMITTED in bellui, so the IME's replacement of it is a committed
	            // edit too — the explicit-range replaceText shape (pre-rebrand tracker #1007), the
	            // range being the span super is about to replace. bellui and the
	            // buffer stay in lockstep; no bellui preedit is opened, so composing
	            // stays false and state pushes keep flowing.
	            if (!deferCommitted()) {
	                String buf = mBelluiBuffer.toString();
	                int s16 = Math.min(Math.min(cs, ce), buf.length());
	                int e16 = Math.min(Math.max(cs, ce), buf.length());
	                keyboardReplace(a11yRuneFromUtf16(buf, s16),
	                        a11yRuneFromUtf16(buf, e16), text.toString());
	            }
	            superEdit++;
	            boolean r = super.setComposingText(text, newCursorPosition);
	            superEdit--;
	            afterEdit();
	            return r;
	        }
	        // Fresh preedit at the caret (CJK and other composing IMEs): bellui-side
	        // composition — display-only, outside the document until commit. A preedit
	        // opening mid-batch flushes the pending committed diff first (pre-rebrand tracker #1080) so the
	        // committed edits land as one step before composition starts forwarding
	        // immediately (the flush clears batchBaseText, ending deferral).
	        if (deferCommitted()) {
	            flushBatchDiff();
	        }
	        composing = true;
	        composingText = text.toString();
	        keyboardComposing(composingText, composeCursor(composingText, newCursorPosition));
	        superEdit++;
	        boolean r = super.setComposingText(text, newCursorPosition);
	        superEdit--;
	        afterEdit();
	        return r;
	    }

	    @Override
	    public boolean setComposingRegion(int start, int end) {
	        // The IME marks already-committed text (autocorrect recorrection,
	        // word-granular re-edit) as the composing region. Gboard does this to
	        // the word at the caret THE MOMENT a field is focused, so this path is
	        // hot on every latin session, not a CJK corner (pre-rebrand tracker #1021).
	        //
	        // Non-destructive, matching both the platform contract and Flutter's
	        // InputConnectionAdaptor (a pure super delegation): only the span
	        // markers move — the text stays committed, in the buffer AND in bellui.
	        // The IME's later edit of the region arrives via setComposingText/
	        // commitText, which forward it as a committed replace of the span
	        // range (above/below).
	        //
	        // This used to lift the region OUT of bellui's document
	        // (keyboardReplace(region, "") + keyboardComposing(region)) to reuse
	        // the bellui preedit machinery. That was doubly wrong (pre-rebrand tracker #1021, measured
	        // on-device): the splice was destructive — an abandoned or misaligned
	        // recompose permanently deleted document text — and it set
	        // composing=true for the whole session (even for an EMPTY region),
	        // which deadlocked the bellui→IME state push: composing → push skipped →
	        // no updateSelection → the IME never learns the caret moved (TalkBack
	        // granularity moves don't go through it) → it never finishes composing
	        // → composing never clears — so typing after a TalkBack caret move
	        // committed into the stale region, where the caret USED to be.
	        //
	        // A recompose arriving while a genuine bellui preedit is active would
	        // leave the buffer holding preedit text that bellui never committed
	        // (super only moves the markers); converge first by committing the
	        // preedit — the IME is re-marking, so it considers composition over.
	        if (composing) {
	            composing = false;
	            keyboardComposeCommit(composingText);
	            composingText = "";
	        }
	        superEdit++;
	        boolean r = super.setComposingRegion(start, end);
	        superEdit--;
	        afterEdit();
	        return r;
	    }

	    @Override
	    public boolean commitText(CharSequence text, int newCursorPosition) {
	        if (composing) {
	            // A composition finalised (candidate chosen / accepted): commit the
	            // preedit as the given text through bellui's compose-commit path.
	            composing = false;
	            composingText = "";
	            keyboardComposeCommit(text.toString());
	            superEdit++;
	            boolean rc = super.commitText(text, newCursorPosition);
	            superEdit--;
	            afterEdit();
	            return rc;
	        }
	        int cs = getComposingSpanStart(mBelluiBuffer);
	        int ce = getComposingSpanEnd(mBelluiBuffer);
	        if (cs >= 0 && ce >= 0) {
	            // Region recompose finalised (see setComposingRegion): super
	            // replaces the SPAN, not the selection, so forward exactly that —
	            // a committed replace of the span range.
	            if (!deferCommitted()) {
	                String bufC = mBelluiBuffer.toString();
	                int s16 = Math.min(Math.min(cs, ce), bufC.length());
	                int e16 = Math.min(Math.max(cs, ce), bufC.length());
	                forwardReplace(a11yRuneFromUtf16(bufC, s16),
	                        a11yRuneFromUtf16(bufC, e16), text.toString());
	            }
	            superEdit++;
	            boolean rc = super.commitText(text, newCursorPosition);
	            superEdit--;
	            afterEdit();
	            return rc;
	        }
	        // Plain commit — soft-keyboard tap, gesture typing, autocorrect
	        // acceptance. Replace the current selection (or insert at the caret when
	        // collapsed) as ONE gated, undo-recorded bellui edit, so typing over a
	        // selection replaces it in a single step (pre-rebrand tracker #748). Read the selection
	        // BEFORE super mutates the buffer.
	        if (!deferCommitted()) {
	            String buf = mBelluiBuffer.toString();
	            int s = Selection.getSelectionStart(mBelluiBuffer);
	            int e = Selection.getSelectionEnd(mBelluiBuffer);
	            if (s < 0) s = buf.length();
	            if (e < 0) e = buf.length();
	            int rs = a11yRuneFromUtf16(buf, Math.min(s, e));
	            int re = a11yRuneFromUtf16(buf, Math.max(s, e));
	            forwardReplace(rs, re, text.toString());
	        }
	        superEdit++;
	        boolean r = super.commitText(text, newCursorPosition);
	        superEdit--;
	        afterEdit();
	        return r;
	    }

	    // replaceText is how a modern IME replaces a word WITHOUT composing —
	    // Gboard's suggestion-chip pick and latin autocorrect travel through it
	    // (added in API 34). A latin/US Gboard never composes AS IT TYPES: measured
	    // on-device, it commits each character and shows no underline even in a
	    // stock EditText (the as-you-type underline is a CJK-mode thing) — though
	    // it DOES mark the committed word at the caret via setComposingRegion on
	    // every connect (pre-rebrand tracker #1021). So for latin the chip replace arrives HERE and
	    // nowhere else — this override is what makes the feature work at all.
	    //
	    // Without this override BaseInputConnection's default implementation edits
	    // getEditable() — our bellui-owned buffer — directly, and bellui is never told:
	    // the buffer gains the correction while bellui keeps the misspelling, they
	    // desync permanently, and every later push is either a spurious
	    // restartInput (killing the IME session) or a dropped echo (freezing the
	    // buffer's caret so taps are overridden). That was the real pre-rebrand tracker #1007 bug.
	    //
	    // Unlike commitText, the range is given EXPLICITLY by the IME (absolute
	    // UTF-16 offsets into the buffer), so map it straight to bellui's rune space
	    // and forward as one gated, undo-recorded edit; super then mutates the
	    // buffer so both stay in lockstep.
	    @Override
	    public boolean replaceText(int start, int end, CharSequence text,
	            int newCursorPosition, android.view.inputmethod.TextAttribute attr) {
	        // replaceText also ends any composition (super drops the composing
	        // span). Clear our mirror of that state too: a stale composing==true
	        // would make every later bellui push skip (doSetKeyboardState bails while
	        // composing) and wedge the buffer.
	        if (composing) {
	            composing = false;
	            composingText = "";
	        }
	        if (!deferCommitted()) {
	            String buf = mBelluiBuffer.toString();
	            int s16 = Math.max(0, Math.min(Math.min(start, end), buf.length()));
	            int e16 = Math.max(0, Math.min(Math.max(start, end), buf.length()));
	            forwardReplace(a11yRuneFromUtf16(buf, s16), a11yRuneFromUtf16(buf, e16),
	                    text == null ? "" : text.toString());
	        }
	        superEdit++;
	        boolean r = super.replaceText(start, end, text, newCursorPosition, attr);
	        superEdit--;
	        afterEdit();
	        return r;
	    }

	    @Override
	    public boolean finishComposingText() {
	        if (composing) {
	            // The composition was accepted as typed (no explicit commit).
	            composing = false;
	            keyboardComposeCommit(composingText);
	            composingText = "";
	        }
	        // A region-recompose span over committed text (composing == false)
	        // needs no bellui edit: super only removes the span markers, the text
	        // stays — and bellui already holds it.
	        superEdit++;
	        boolean r = super.finishComposingText();
	        superEdit--;
	        afterEdit();
	        return r;
	    }

	    @Override
	    public boolean deleteSurroundingText(int beforeLength, int afterLength) {
	        // Per the InputConnection contract this deletes beforeLength UTF-16 units
	        // BEFORE the selection and afterLength units AFTER it — the selected text
	        // itself is never deleted here (an IME replacing a selection commits over
	        // it instead), and BaseInputConnection.super does exactly that to the
	        // buffer: content.delete(a - beforeLength, a) and content.delete(b, b +
	        // afterLength). Deleting one span ACROSS the selection, as this used to,
	        // both diverged bellui from the buffer (super deleted only the two outer
	        // ranges) and turned a select-all + keypress into delete-all + insert —
	        // two undo steps with an empty document between them (pre-rebrand tracker #1007).
	        //
	        // Snap the boundaries so a surrogate pair is never split (the framework
	        // contract deletes the whole pair). The trailing range goes first so
	        // deleting it leaves the leading range's offsets unshifted. Both lengths
	        // non-zero is two bellui edits (two undo steps); IMEs send one side at a
	        // time in practice (backspace is before=1, after=0).
	        String buf = mBelluiBuffer.toString();
	        int s = Math.max(0, Selection.getSelectionStart(mBelluiBuffer));
	        int e = Math.max(0, Selection.getSelectionEnd(mBelluiBuffer));
	        int selMin = Math.min(s, e), selMax = Math.max(s, e);

	        if (afterLength > 0 && selMax < buf.length()) {
	            int end = Math.min(buf.length(), selMax + afterLength);
	            if (end > 0 && end < buf.length()
	                    && Character.isLowSurrogate(buf.charAt(end))
	                    && Character.isHighSurrogate(buf.charAt(end - 1))) {
	                end++;
	            }
	            if (selMax < end && !deferCommitted()) {
	                keyboardReplace(a11yRuneFromUtf16(buf, selMax),
	                        a11yRuneFromUtf16(buf, end), "");
	            }
	        }
	        if (beforeLength > 0 && selMin > 0) {
	            int start = Math.max(0, selMin - beforeLength);
	            if (start > 0 && start < buf.length()
	                    && Character.isLowSurrogate(buf.charAt(start))
	                    && Character.isHighSurrogate(buf.charAt(start - 1))) {
	                start--;
	            }
	            if (start < selMin && !deferCommitted()) {
	                keyboardReplace(a11yRuneFromUtf16(buf, start),
	                        a11yRuneFromUtf16(buf, selMin), "");
	            }
	        }
	        superEdit++;
	        boolean r = super.deleteSurroundingText(beforeLength, afterLength);
	        superEdit--;
	        afterEdit();
	        return r;
	    }

	    // The code-point-counted variant of deleteSurroundingText (API 24+). It is
	    // the SAME bug class as replaceText (pre-rebrand tracker #1007): BaseInputConnection's default
	    // implementation would edit getEditable() — the bellui-owned buffer — with
	    // nothing forwarded to bellui, desyncing the two permanently. Convert the
	    // code-point counts to UTF-16 units against the buffer and reuse the
	    // handled path above.
	    @Override
	    public boolean deleteSurroundingTextInCodePoints(int beforeLength, int afterLength) {
	        String buf = mBelluiBuffer.toString();
	        int s = Math.max(0, Selection.getSelectionStart(mBelluiBuffer));
	        int e = Math.max(0, Selection.getSelectionEnd(mBelluiBuffer));
	        int selMin = Math.min(s, e), selMax = Math.max(s, e);
	        int before16 = selMin;
	        if (beforeLength > 0) {
	            int cps = Math.min(beforeLength, buf.codePointCount(0, selMin));
	            before16 = selMin - buf.offsetByCodePoints(selMin, -cps);
	        } else {
	            before16 = 0;
	        }
	        int after16 = 0;
	        if (afterLength > 0) {
	            int cps = Math.min(afterLength, buf.codePointCount(selMax, buf.length()));
	            after16 = buf.offsetByCodePoints(selMax, cps) - selMax;
	        }
	        return deleteSurroundingText(before16, after16);
	    }

	    // The keyboard's Done key on a single-line field submits it and closes
	    // the keyboard; the bellui field keeps the focus, as on iOS, and a tap
	    // on it brings the keyboard back (owner decision on #822).
	    // BaseInputConnection would send an Enter key instead, which only
	    // submitted, so the keyboard stayed up over the page.
	    @Override
	    public boolean performEditorAction(int actionCode) {
	        if (actionCode == EditorInfo.IME_ACTION_DONE) {
	            if (deferCommitted()) {
	                flushBatchDiff();
	            }
	            // Go delivers the Return and closes the keyboard, and remembers
	            // it was dismissed: hiding it here was undone at once by the
	            // re-show that follows any overlay change (the caret handle
	            // leaving on Return).
	            keyboardDone();
	            return true;
	        }
	        return super.performEditorAction(actionCode);
	    }

	    @Override
	    public boolean sendKeyEvent(KeyEvent event) {
	        // The IME's editing-panel arrow keys, and Home and End (#2043), arrive here, not through the
	        // native input queue; delegating them to super would deliver them to
	        // the focused IME-host EditText, whose empty document swallows them —
	        // bellui's caret never moved (pre-rebrand tracker #1029). Route the DOWN into bellui's key
	        // path (the caret move returns via the state push) and consume both
	        // directions so the shadow never sees a stray UP.
	        int arrowCode = event.getKeyCode();
	        if (arrowCode == KeyEvent.KEYCODE_DPAD_UP || arrowCode == KeyEvent.KEYCODE_DPAD_DOWN
	                || arrowCode == KeyEvent.KEYCODE_DPAD_LEFT || arrowCode == KeyEvent.KEYCODE_DPAD_RIGHT
	                || arrowCode == KeyEvent.KEYCODE_MOVE_HOME || arrowCode == KeyEvent.KEYCODE_MOVE_END) {
	            if (event.getAction() == KeyEvent.ACTION_DOWN) {
	                // Forward the meta-state so Shift+Arrow extends the selection
	                // (pre-rebrand tracker #1083). An arrow the keyboard app sends
	                // here does not also come on the native input queue.
	                keyboardArrow(arrowCode, event.getMetaState());
	            }
	            return true;
	        }
	        if (event.getAction() == KeyEvent.ACTION_UP && event.getKeyCode() == consumedDownKey) {
	            consumedDownKey = KeyEvent.KEYCODE_UNKNOWN;
	            return true;
	        }
	        if (event.getAction() == KeyEvent.ACTION_DOWN) {
	            int code = event.getKeyCode();
	            // Hardware-keyboard shortcut (Ctrl/Alt/Meta + key, e.g. Ctrl+A/
	            // C/V/X): Gboard routes these here with getUnicodeChar()==0, not
	            // through the native input queue, so delegating to super would
	            // drop them on the inert host EditText. Forward the keycode +
	            // meta-state to bellui's shortcut path and consume it (pre-rebrand tracker #1077). Bare
	            // modifier keys, and Shift-only combos (plain uppercase, which
	            // arrive via commitText), are excluded.
	            int meta = event.getMetaState();
	            if ((meta & (KeyEvent.META_CTRL_ON | KeyEvent.META_ALT_ON | KeyEvent.META_META_ON)) != 0
	                    && !KeyEvent.isModifierKey(code)) {
	                // A shortcut does not mutate the shadow buffer, so it cannot ride
	                // the batch diff — land any pending committed edit first, then
	                // forward it (pre-rebrand tracker #1080).
	                if (deferCommitted()) {
	                    flushBatchDiff();
	                }
	                keyboardShortcut(code, meta);
	                consumedDownKey = code;
	                return true;
	            }
	            if (code == KeyEvent.KEYCODE_TAB) {
	                // Tab carries a unicode char (9), so the printable-key
	                // branch below sent it on as typed text, which has no key
	                // code: bellui dropped it as unprintable and the focus never
	                // left the field (#1928). Forward it as the key it is, with
	                // its meta-state so Shift+Tab goes backwards.
	                if (deferCommitted()) {
	                    flushBatchDiff();
	                }
	                keyboardShortcut(code, meta);
	                consumedDownKey = code;
	                return true;
	            }
	            if (code == KeyEvent.KEYCODE_DEL) {
	                // Soft/hardware backspace: delete the selection, else one code
	                // point before the caret, through bellui's delete path. Maintain
	                // the buffer here rather than via super: with fullEditor=true,
	                // BaseInputConnection.sendKeyEvent dispatches to the host
	                // EditText's own (unused) text, not our buffer, so the buffer
	                // would go stale until the next push. Keep it coherent for an
	                // immediate IME re-query.
	                // Backspace mutates mBelluiBuffer below, so inside a batch the diff
	                // captures the deletion — defer the forward, don't double it (pre-rebrand tracker #1080).
	                if (!deferCommitted()) {
	                    keyboardDelete();
	                }
	                int s = Math.max(0, Selection.getSelectionStart(mBelluiBuffer));
	                int e = Math.max(0, Selection.getSelectionEnd(mBelluiBuffer));
	                if (s != e) {
	                    mBelluiBuffer.delete(Math.min(s, e), Math.max(s, e));
	                } else if (s > 0) {
	                    int prev = mBelluiBuffer.toString().offsetByCodePoints(s, -1);
	                    mBelluiBuffer.delete(prev, s);
	                }
	                afterEdit();
	                consumedDownKey = code;
	                return true;
	            }
	            if (code == KeyEvent.KEYCODE_ENTER || code == KeyEvent.KEYCODE_NUMPAD_ENTER) {
	                // Route Enter to bellui (a newline in a multiline field, or submit
	                // on a single-line one). The following push reconciles the buffer
	                // to bellui's resulting document. Enter does not mutate the shadow
	                // buffer, so flush any pending batch diff first (pre-rebrand tracker #1080).
	                if (deferCommitted()) {
	                    flushBatchDiff();
	                }
	                keyboardTyped("\n");
	                consumedDownKey = code;
	                return true;
	            }
	            if (code == KeyEvent.KEYCODE_FORWARD_DEL) {
	                // Forward-delete routes super to the host EditText, not mBelluiBuffer,
	                // so it cannot ride the batch diff — flush any pending edit first
	                // and forward immediately (pre-rebrand tracker #1080).
	                if (deferCommitted()) {
	                    flushBatchDiff();
	                }
	                String buf = mBelluiBuffer.toString();
	                int e16 = Math.max(0, Math.min(Selection.getSelectionEnd(mBelluiBuffer), buf.length()));
	                if (e16 < buf.length()) {
	                    int next = buf.offsetByCodePoints(e16, 1);
	                    keyboardReplace(a11yRuneFromUtf16(buf, e16),
	                            a11yRuneFromUtf16(buf, next), "");
	                }
	                superEdit++;
	                boolean r = super.sendKeyEvent(event);
	                superEdit--;
	                return r;
	            }
	            // Non-composing printable keys — the spacebar and the digit keys in
	            // a CJK input mode (Gboard's candidate-selection keys), and any key
	            // the IME chooses to deliver as a keystroke rather than compose —
	            // arrive HERE via sendKeyEvent carrying a unicode char, NOT via
	            // commitText, and a real EditText would insert them. Dropping them to
	            // super (which edits the unused host-EditText document, not
	            // mBelluiBuffer) silently ate the spacebar and digits in Pinyin mode
	            // (pre-rebrand tracker #1101). Insert the char through bellui's typed-rune path (which
	            // honours NumericEntry filtering) and let the following state push
	            // reconcile the shadow buffer — the same model the Enter key above
	            // uses, so no hand-mutation of mBelluiBuffer (which risks an
	            // out-of-bounds when its selection trails bellui's document). Only the
	            // DOWN inserts: an ordinary latin key's DOWN comes via commitText and
	            // only its UP echoes here, so acting on the DOWN never doubles normal
	            // typing. Restricted to non-password text fields — password/number
	            // fields don't compose, so Gboard passes their hardware keys through
	            // the native queue (handled there), and inserting from sendKeyEvent
	            // as well could double.
	            int uch = event.getUnicodeChar();
	            int it = mTextEdit.getInputType();
	            int variation = it & InputType.TYPE_MASK_VARIATION;
	            boolean prose = (it & InputType.TYPE_MASK_CLASS) == InputType.TYPE_CLASS_TEXT
	                    && variation != InputType.TYPE_TEXT_VARIATION_PASSWORD
	                    && variation != InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD
	                    && variation != InputType.TYPE_TEXT_VARIATION_WEB_PASSWORD;
	            if (uch != 0 && prose
	                    && (event.getMetaState() & (KeyEvent.META_CTRL_ON | KeyEvent.META_ALT_ON | KeyEvent.META_META_ON)) == 0) {
	                if (deferCommitted()) {
	                    flushBatchDiff();
	                }
	                keyboardTyped(new String(Character.toChars(uch)));
	                consumedDownKey = code;
	                return true;
	            }
	        }
	        superEdit++;
	        boolean r = super.sendKeyEvent(event);
	        superEdit--;
	        return r;
	    }

	    @Override
	    public boolean setSelection(int start, int end) {
	        // An active bellui-side preedit is display-only — outside bellui's
	        // committed document — so buffer offsets and bellui offsets disagree
	        // by the preedit length and the forwarded selection would come up
	        // short by exactly that many characters (pre-rebrand tracker #1032). Converge first by
	        // committing it: the IME moving the selection treats the composition
	        // as settled (the same rule setComposingRegion applies), and the
	        // ordered event queue lands the commit before the selection, so the
	        // offsets below resolve against the converged document.
	        if (composing) {
	            composing = false;
	            keyboardComposeCommit(composingText);
	            composingText = "";
	        }
	        // The IME moving the caret or selecting a range (Select All,
	        // spacebar cursor control). super keeps the buffer coherent; the
	        // selection is also forwarded to bellui (pre-rebrand tracker #1030) — bellui owns the
	        // caret, so a buffer-only selection is invisible (no highlight, no
	        // Copy/Cut on the a11y node) and the next state push collapses it.
	        // Not flushed mid-batch on purpose (pre-rebrand tracker #1080): the canonical Select-all-
	        // then-type batch issues this BEFORE the commit, so flushing here (a
	        // no-op that would still clear batchBaseText) would end deferral early
	        // and un-coalesce the following edit. The immediate forward is safe —
	        // endBatchEdit's coalesced keyboardReplace carries explicit offsets and
	        // resets the caret, superseding this selection.
	        String buf = mBelluiBuffer.toString();
	        int s16 = Math.max(0, Math.min(Math.min(start, end), buf.length()));
	        int e16 = Math.max(0, Math.min(Math.max(start, end), buf.length()));
	        keyboardSetSelection(a11yRuneFromUtf16(buf, s16), a11yRuneFromUtf16(buf, e16));
	        superEdit++;
	        boolean r = super.setSelection(start, end);
	        superEdit--;
	        // ACK the change (InputConnection contract): the editor must report
	        // updateSelection after EVERY selection change, including ones the
	        // IME itself made. Without it Gboard keeps composing against a
	        // stale region, and typing after Select All extends that word
	        // instead of committing over the selection (pre-rebrand tracker #1030).
	        afterEdit();
	        return r;
	    }

	    @Override
	    public boolean beginBatchEdit() {
	        // Snapshot the committed buffer at the IME's OUTERMOST batch so endBatchEdit
	        // can coalesce every committed edit inside it into one diff (pre-rebrand tracker #1080). Skip
	        // batches super opens internally (superEdit>0) and composition (the buffer
	        // then holds the display-only preedit, which forwards immediately anyway).
	        if (superEdit == 0 && batchDepth == 0 && !composing && mBelluiBuffer != null) {
	            batchBaseText = mBelluiBuffer.toString();
	        }
	        batchDepth++;
	        return super.beginBatchEdit();
	    }

	    @Override
	    public boolean endBatchEdit() {
	        boolean stillNested = super.endBatchEdit();
	        if (batchDepth > 0) {
	            batchDepth--;
	        }
	        // Only the IME's own outer endBatchEdit flushes; a super-internal batch
	        // (superEdit>0) just unwinds depth, leaving batchBaseText for the outer one.
	        if (batchDepth == 0 && superEdit == 0) {
	            // Forward the coalesced committed edit (one keyboardReplace → one undo
	            // step) BEFORE pushing the settled selection/extracted text.
	            flushBatchDiff();
	            updateImeSelection();
	        }
	        return stillNested;
	    }

	    // The IME requests extracted-text monitoring to run predictive text; serve
	    // the bellui-owned buffer and (in updateImeSelection) push updateExtractedText
	    // after each settled edit so its view stays live.
	    @Override
	    public ExtractedText getExtractedText(ExtractedTextRequest request, int flags) {
	        if (request != null && (flags & GET_EXTRACTED_TEXT_MONITOR) != 0) {
	            monitorExtract = true;
	            extractToken = request.token;
	            extractHint = request.hintMaxChars;
	        }
	        // A direct request re-baselines the IME's cache: serve full text —
	        // windowed at the IME's own hintMaxChars for large documents
	        // (pre-rebrand tracker #1009) — never a partial (the IME may hold nothing yet).
	        return buildExtractedText(request != null ? request.hintMaxChars : 0, false);
	    }
	}

	@Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        if (requestCode == AUTH_TAB_CODE) {
            authTabReturned(resultCode, data);
            return;
        }
        if (requestCode == FILE_OPEN_MULTI_CODE) {
            // dialog was cancelled
            if (resultCode != Activity.RESULT_OK) {
                filePickerMultiReturned("");
                return;
            }

            // Multiple choices arrive as ClipData items; a single choice in
            // multi mode arrives as plain data. Joined with newlines, which
            // cannot occur inside a content URI.
            StringBuilder uris = new StringBuilder();
            android.content.ClipData clip = data.getClipData();
            if (clip != null) {
                for (int i = 0; i < clip.getItemCount(); i++) {
                    if (i > 0) {
                        uris.append('\n');
                    }
                    uris.append(clip.getItemAt(i).getUri().toString());
                }
            } else if (data.getData() != null) {
                uris.append(data.getData().toString());
            }
            filePickerMultiReturned(uris.toString());
            return;
        }

        // unhandled request
        if (requestCode != FILE_OPEN_CODE && requestCode != FILE_SAVE_CODE
                && requestCode != FILE_OPEN_FOLDER_CODE) {
            return;
        }

        // dialog was cancelled
        if (resultCode != Activity.RESULT_OK) {
            filePickerReturned("");
            return;
        }

        Uri uri = data.getData();
        if (requestCode == FILE_OPEN_FOLDER_CODE) {
            takePersistableFolderPermission(uri, data.getFlags());
        }
        filePickerReturned(uri.toString());
    }

    // takePersistableFolderPermission keeps the grant the picker just handed
    // over across process death, so an app can store the folder URI and reopen
    // it later instead of re-prompting on every launch (#303). It takes only
    // the flags the result actually carries: asking for more throws.
    private void takePersistableFolderPermission(Uri uri, int intentFlags) {
        if (uri == null || Build.VERSION.SDK_INT < Build.VERSION_CODES.KITKAT) {
            return;
        }
        int flags = intentFlags
                & (Intent.FLAG_GRANT_READ_URI_PERMISSION | Intent.FLAG_GRANT_WRITE_URI_PERMISSION);
        if (flags == 0) {
            return;
        }
        try {
            getContentResolver().takePersistableUriPermission(uri, flags);
        } catch (SecurityException e) {
            // The provider offered no persistable grant. The URI still works
            // for this process; it just will not survive a restart, which is
            // the behaviour every pick had before.
            Log.w("Bellui", "could not persist folder grant: " + e);
        }
    }

    // Back arrives here on Android 12 and older, and on 13 to 15 unless the
    // manifest opts into android:enableOnBackInvokedCallback. An app targeting
    // API 36 on Android 16 gets neither this call nor KEYCODE_BACK; Back comes
    // through BackCallback instead (#935).
    @Override
    public void onBackPressed() {
        handleBack();
    }

    private void handleBack() {
        if (goNativeActivity.keyboardUp) {
            hideKeyboard();
            keyboardDismissed(); // the user closed it (#806)
            return;
        }

        // skip the default behaviour - we can call finishActivity if we want to go back
        backPressed();
    }

    // BackCallback receives Back where the system dispatches it to
    // OnBackInvokedCallbacks: always on Android 16 for an app targeting API 36,
    // and on 13 to 15 when the manifest sets enableOnBackInvokedCallback. It is
    // registered for the activity's whole life, so the system never handles
    // Back itself; bellui closes the keyboard, an overlay or a dialog, and
    // only finishActivity leaves the app, as on the onBackPressed path. A
    // class of its own keeps the API 33 types out of GoNativeActivity, which
    // still loads on API 21.
    private static final class BackCallback implements android.window.OnBackInvokedCallback {
        private final GoNativeActivity activity;

        private BackCallback(GoNativeActivity activity) {
            this.activity = activity;
        }

        static void register(GoNativeActivity activity) {
            activity.getOnBackInvokedDispatcher().registerOnBackInvokedCallback(
                    android.window.OnBackInvokedDispatcher.PRIORITY_DEFAULT, new BackCallback(activity));
        }

        @Override
        public void onBackInvoked() {
            activity.handleBack();
        }
    }

    public void finishActivity() {
        runOnUiThread(new Runnable() {
            @Override
            public void run() {
                GoNativeActivity.super.onBackPressed();
            }
        });
    }

    @Override
    public void onConfigurationChanged(Configuration config) {
        super.onConfigurationChanged(config);
        updateTheme(config);
    }

    protected void updateTheme(Configuration config) {
        boolean dark = (config.uiMode & Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES;
        setDarkMode(dark);
    }

    // -------------------------------------------------------------------------
    // Accessibility bridge (pre-rebrand tracker #488) — virtual-node provider approach (pre-rebrand tracker #1104).
    //
    // Go stages one entry per semantic element and commits a frame; the commit
    // reconciles a map of per-node state records (A11yProxy) behind ONE
    // full-screen, touch-transparent host View (A11yHostView) whose
    // AccessibilityNodeProvider serves the tree as virtual nodes keyed by the
    // stable Go-side handles. TalkBack resolves any node id on demand straight
    // from the map, so resolution never depends on a real child View staying
    // attached — which is what broke it under the former per-View overlay:
    // the per-frame reconcile's removeView/addView churn invalidated the node
    // ids TalkBack had cached, AccessibilityInteractionClient returned null,
    // and its two-finger scroll never found a node to send
    // ACTION_SCROLL_FORWARD to (pre-rebrand tracker #1104). The host intercepts framework hover
    // events to drive touch exploration over the virtual nodes and handles
    // accessibility focus itself (the ExploreByTouchHelper model, as Flutter
    // and Compose do). Real touches still fall through to the GL surface, and
    // actions are sent back to Go via the accessibilityAction native method.
    //
    // Role and flag values mirror the wire enums in the Go driver
    // (internal/driver/mobile/accessibility.go) — keep them in sync.
    // -------------------------------------------------------------------------

    static final int A11Y_ROLE_BUTTON     = 1;
    static final int A11Y_ROLE_TEXT       = 2;
    static final int A11Y_ROLE_LINK       = 3;
    static final int A11Y_ROLE_IMAGE      = 4;
    static final int A11Y_ROLE_CHECKBOX   = 5;
    static final int A11Y_ROLE_SWITCH     = 6;
    static final int A11Y_ROLE_RADIO      = 7;
    static final int A11Y_ROLE_TAB        = 8;
    static final int A11Y_ROLE_TEXTFIELD  = 9;
    static final int A11Y_ROLE_TEXTAREA   = 10;
    static final int A11Y_ROLE_PASSWORD   = 11;
    static final int A11Y_ROLE_SEARCH     = 12;
    static final int A11Y_ROLE_SLIDER     = 13;
    static final int A11Y_ROLE_PROGRESS   = 14;
    static final int A11Y_ROLE_SPIN       = 15;
    static final int A11Y_ROLE_HEADING    = 16;
    static final int A11Y_ROLE_LISTITEM   = 17;
    static final int A11Y_ROLE_COMBO      = 18;
    static final int A11Y_ROLE_MENUITEM   = 19;
    static final int A11Y_ROLE_TREEITEM   = 20;
    static final int A11Y_ROLE_CELL       = 21;
    // Virtualized grid/table container (pre-rebrand tracker #817): the one container role the flat
    // overlay keeps. Its proxy is a ViewGroup hosting the visible cell proxies,
    // so TalkBack associates the cells' CollectionItemInfo with its
    // CollectionInfo (full logical extent) and ACTION_SCROLL_TO_POSITION can
    // bring any off-viewport cell into view.
    static final int A11Y_ROLE_GRID       = 22;

    static final int A11Y_FLAG_DISABLED      = 1;
    static final int A11Y_FLAG_SELECTED      = 2;
    static final int A11Y_FLAG_CHECKED       = 4;
    static final int A11Y_FLAG_CHECKABLE     = 8;
    static final int A11Y_FLAG_PRESSABLE     = 16;
    static final int A11Y_FLAG_ADJUSTABLE    = 32;
    static final int A11Y_FLAG_DISMISSABLE   = 64;
    // Keep bit positions in sync with internal/driver/mobile/accessibility.go.
    static final int A11Y_FLAG_FOCUSED       = 128;
    static final int A11Y_FLAG_SCROLLABLE    = 256;
    static final int A11Y_FLAG_LONGPRESSABLE = 512;
    static final int A11Y_FLAG_TEXT_EDITABLE = 1024;
    static final int A11Y_FLAG_CURSOR        = 16384;

    static final int A11Y_ACTION_ACTIVATE        = 1;
    static final int A11Y_ACTION_INCREMENT       = 2;
    static final int A11Y_ACTION_DECREMENT       = 3;
    static final int A11Y_ACTION_DISMISS         = 4;
    static final int A11Y_ACTION_STATE_CHANGED   = 5;
    static final int A11Y_ACTION_SCROLL_FORWARD  = 6;
    static final int A11Y_ACTION_SCROLL_BACKWARD = 7;
    static final int A11Y_ACTION_LONG_PRESS      = 8;

    // Custom accessibility actions (pre-rebrand tracker #1025): a declared widget action with no
    // standard Android semantic (undo/redo on an editor, ...) arrives with a
    // small Go-side registry id. It is registered on the node as an
    // AccessibilityAction with id A11Y_CUSTOM_ACTION_BASE + registry id (a
    // block clear of the framework action ids and of android/app resource
    // ids), and dispatched back to Go as action kind A11Y_ACTION_CUSTOM +
    // registry id. Keep A11Y_ACTION_CUSTOM in sync with
    // internal/driver/mobile/accessibility.go's mobileA11yActionCustom.
    static final int A11Y_CUSTOM_ACTION_BASE = 0x0ff00000;
    static final int A11Y_ACTION_CUSTOM      = 0x1000;

    // Editable-text action kinds sent through accessibilityTextAction (pre-rebrand tracker #974
    // option D). Offsets are RUNE indices into the node's document — this side
    // converts from UTF-16 via codePointCount/offsetByCodePoints — and every
    // edit lands on the widget's gated, undo-recorded paths in Go. Keep in
    // sync with internal/driver/mobile/accessibility.go.
    static final int A11Y_TEXTACT_SET_SELECTION = 1;
    static final int A11Y_TEXTACT_REPLACE       = 2;
    static final int A11Y_TEXTACT_SET_TEXT      = 3;
    static final int A11Y_TEXTACT_INSERT        = 4;

    private static A11yHostView mA11yContainer;

    // Node ids are the Go-side handles (always >= 1); 0 doubles as "no node"
    // and as the wire's synthetic root parent id.
    private static final int A11Y_NO_NODE = 0;
    // The virtual node holding the screen reader's accessibility focus, and
    // the one under the touch-exploration hover pointer. With a node provider
    // the framework tracks neither for us (it only does for real Views), so
    // ACTION_ACCESSIBILITY_FOCUS/CLEAR and hover mapping are handled here.
    // UI thread only.
    private static int mA11yFocusedId = A11Y_NO_NODE;
    private static int mA11yHoveredId = A11Y_NO_NODE;

    // Reading order of the virtual tree, rebuilt on every commit: parent node
    // id (A11Y_NO_NODE = the host root) -> child node ids in wire order. The
    // provider serves children from these lists. UI thread only.
    private static final java.util.HashMap<Integer, java.util.ArrayList<Integer>> mA11yChildOrder =
            new java.util.HashMap<Integer, java.util.ArrayList<Integer>>();

    // Staging buffer — written from Go threads (via JNI), consumed on the UI
    // thread. Each node is int[]{id, role, flags, x, y, w, h, parent, row,
    // col, rowCount, colCount, selStart(rune), selEnd(rune)} plus
    // String[]{label, value, hint, text, customActs, textLayout}.
    private static final java.util.List<int[]> sA11yData = new java.util.ArrayList<int[]>();
    private static final java.util.List<String[]> sA11yStrings = new java.util.ArrayList<String[]>();
    // Signature of the last committed layout; skip UI work when nothing changed.
    private static String sA11ySignature = null;

    // Persistent per-node state records, keyed by nodeId, reconciled in place
    // across commits (see reconcileA11yNodes) so TalkBack's cached node ids
    // stay resolvable and its accessibility focus survives value and position
    // changes.
    private static final java.util.HashMap<Integer, A11yProxy> mA11yProxies =
            new java.util.HashMap<Integer, A11yProxy>();

    // Mutable per-node state behind one virtual node. The host View's
    // AccessibilityNodeProvider reads these fields live, so a reconcile
    // updates the published node in place.
    private static final class A11yProxy {
        final int nodeId;
        int role, flags, x, y, w, h;
        // Virtualized-grid association (pre-rebrand tracker #817): the grid proxy this node nests
        // under (0 = the root overlay), the node's display cell coordinates
        // (-1 = not a grid item) and, for a grid proxy, the collection extent.
        int parentId, row = -1, col = -1, rowCount, colCount;
        String label = "", value = "", hint = "";
        // Editable-text document (pre-rebrand tracker #974 option D): the live text of a
        // text-input node backed by the Go text seam, with its selection in
        // UTF-16 units (-1/-1 = the node carries no document). The selection
        // is stored RAW — selStart is the anchor and selEnd the free cursor,
        // so it may be reversed after extend-backward granularity moves; node
        // publication normalizes, traversal keeps the true cursor end.
        // Granularity moves and edits mutate these optimistically (the action
        // must answer synchronously; the Go dispatch is queued) and the
        // per-frame reconcile converges them onto widget truth.
        String text = "";
        int selStart16 = -1, selEnd16 = -1;
        // Custom accessibility actions (pre-rebrand tracker #1025): the encoded wire string and
        // its parsed (Go registry id, localized label) pairs; null when the
        // node offers none. Parsed once per change in the reconcile.
        String customActs = "";
        int[] customIds;
        String[] customLabels;
        // Visual-layout sidecar (pre-rebrand tracker #995), present only on the focused editor:
        // the encoded wire string and its parsed forms. lineBounds16 holds
        // UTF-16 boundary offsets of consecutive visual (soft-wrapped) lines
        // around the caret — line i of the window is [b[i], b[i+1]) — for
        // LINE-granularity traversal on TalkBack versions that don't
        // self-compute soft-wrap lines. charLocStart16/charLocRects hold
        // per-UTF-16-char rectangles (container px, 4 floats per char,
        // NaN = no geometry) around the selection, served through the
        // EXTRA_DATA_TEXT_CHARACTER_LOCATION_KEY request. Parsed once per
        // change in the reconcile.
        String textLayout = "";
        int[] lineBounds16;
        int charLocStart16 = -1;
        float[] charLocRects;

        A11yProxy(int nodeId) {
            this.nodeId = nodeId;
        }
    }

    // Called from Go (via JNI) before each frame's tree is staged.
    static boolean isAccessibilityEnabled() {
        AccessibilityManager am =
                (AccessibilityManager) goNativeActivity.getSystemService(Context.ACCESSIBILITY_SERVICE);
        return am != null && am.isEnabled();
    }

    // Called once from Go (via JNI) when the window shows.
    static void setupAccessibility() {
        goNativeActivity.doSetupAccessibility();
    }

    void doSetupAccessibility() {
        runOnUiThread(new Runnable() {
            @Override
            public void run() {
                boolean first = mA11yContainer == null;
                if (!first && mA11yContainer.getContext() == GoNativeActivity.this) {
                    return; // already set up
                }
                if (mA11yFocusedId != A11Y_NO_NODE) {
                    // The screen reader's focus went with the old window.
                    int gone = mA11yFocusedId;
                    mA11yFocusedId = A11Y_NO_NODE;
                    accessibilityFocusChanged(gone, false);
                }
                mA11yHoveredId = A11Y_NO_NODE;
                // Full-screen transparent host of the virtual accessibility
                // tree. It has no child Views and intercepts no touch events;
                // its AccessibilityNodeProvider publishes the semantic
                // elements.
                mA11yContainer = new A11yHostView(GoNativeActivity.this);
                mA11yContainer.setClickable(false);
                mA11yContainer.setFocusable(false);
                mA11yContainer.setImportantForAccessibility(
                        View.IMPORTANT_FOR_ACCESSIBILITY_YES);

                ViewGroup decorView = (ViewGroup) getWindow().getDecorView();
                decorView.addView(mA11yContainer, new FrameLayout.LayoutParams(
                        FrameLayout.LayoutParams.MATCH_PARENT,
                        FrameLayout.LayoutParams.MATCH_PARENT));

                AccessibilityManager am = (AccessibilityManager)
                        getSystemService(Context.ACCESSIBILITY_SERVICE);
                if (am != null) {
                    if (first) {
                        a11yWatchState(am);
                    }
                    setTouchExploration(am.isTouchExplorationEnabled());
                }

                // Go may be staging a tree right now, and the snapshot below be
                // half of it: its commit must not be skipped as unchanged.
                synchronized (GoNativeActivity.class) {
                    sA11ySignature = null;
                }
                // If Go committed nodes before the UI thread ran, apply them now.
                applyA11ySnapshot();
            }
        });
    }

    // Registered once: the manager belongs to the process and outlives the
    // activity. Static, so that the listeners don't hold the activity that
    // registered them, and tell the one that is there.
    private static void a11yWatchState(AccessibilityManager am) {
        // Rebuild a tree Go was skipping when the screen reader is
        // switched on mid-session.
        am.addAccessibilityStateChangeListener(
                new AccessibilityManager.AccessibilityStateChangeListener() {
            @Override
            public void onAccessibilityStateChanged(boolean enabled) {
                // Notify Go on both transitions: on enable, rebuild a
                // tree Go was skipping; on disable, clear the in-scene
                // focus ring (pre-rebrand tracker #759) — no _FOCUS_CLEARED reaches the
                // proxies when the service is torn down, so the ring
                // would otherwise stay painted.
                goNativeActivity.accessibilityAction(0, A11Y_ACTION_STATE_CHANGED);
            }
        });

        // Bellui consumes touch input through the native AInputQueue,
        // which bypasses the framework's touch-exploration filter, so
        // under TalkBack a single explore tap still reaches Bellui and
        // activates the widget (both single- and double-tap "click").
        // Track touch-exploration state so the driver suppresses raw
        // tap activation while it is on — activation then comes only
        // via the double-tap -> ACTION_CLICK path (pre-rebrand tracker #572 device pass).
        am.addTouchExplorationStateChangeListener(
                new AccessibilityManager.TouchExplorationStateChangeListener() {
            @Override
            public void onTouchExplorationStateChanged(boolean enabled) {
                goNativeActivity.setTouchExploration(enabled);
            }
        });
    }

    // Re-sync the touch-exploration flag whenever the window (re)gains focus.
    // The one-shot query + change-listener in doSetupAccessibility misses the
    // common case where the app *starts* while TalkBack is already active: the
    // startup isTouchExplorationEnabled() can race the service and latch false,
    // and no state-change event follows because nothing changed. Without the
    // flag the driver never suppresses raw taps, so every explore-touch focuses
    // and activates the widget instead of TalkBack's swipe-to-focus /
    // double-tap-to-activate two-stage model (pre-rebrand tracker #945 device pass). Window
    // focus is regained on resume, TalkBack (re)connect and dialog dismiss —
    // exactly where a stale flag needs correcting.
    @Override
    public void onWindowFocusChanged(boolean hasFocus) {
        super.onWindowFocusChanged(hasFocus);
        webviewTrace("activity windowFocus=" + hasFocus);
        if (!hasFocus) {
            return;
        }
        AccessibilityManager am = (AccessibilityManager)
                getSystemService(Context.ACCESSIBILITY_SERVICE);
        if (am != null) {
            setTouchExploration(am.isTouchExplorationEnabled());
        }
        raiseAwaitedKeyboard();
    }

    // Called from Go (via JNI) before rebuilding the accessibility tree.
    static synchronized void clearAccessibilityNodes() {
        sA11yData.clear();
        sA11yStrings.clear();
    }

    // Called from Go (via JNI) to register one accessible element. Kept for
    // APKs whose native library predates the V2 signature; nodes arrive
    // without their virtualized-grid association.
    static synchronized void addAccessibilityNode(int id, int role, int flags,
            String label, String value, String hint,
            int x, int y, int width, int height) {
        addAccessibilityNodeV2(id, role, flags, label, value, hint,
                x, y, width, height, 0, -1, -1, 0, 0);
    }

    // Called from Go (via JNI) to register one accessible element with its
    // virtualized-grid association (pre-rebrand tracker #817): the parent grid node id, the cell's
    // display (row, col) and — for a grid container — the collection extent.
    // Kept for APKs whose native library predates the V3 signature; nodes
    // arrive without their editable-text document.
    static synchronized void addAccessibilityNodeV2(int id, int role, int flags,
            String label, String value, String hint,
            int x, int y, int width, int height,
            int parent, int row, int col, int rowCount, int colCount) {
        addAccessibilityNodeV3(id, role, flags, label, value, hint,
                x, y, width, height, parent, row, col, rowCount, colCount,
                "", -1, -1);
    }

    // Called from Go (via JNI) to register one accessible element with its
    // editable-text document (pre-rebrand tracker #974 option D): the live text of a text-input
    // node and its half-open selection as RUNE offsets (-1/-1 = no document).
    // Kept for APKs whose native library predates the V4 signature; nodes
    // arrive without their custom accessibility actions.
    static synchronized void addAccessibilityNodeV3(int id, int role, int flags,
            String label, String value, String hint,
            int x, int y, int width, int height,
            int parent, int row, int col, int rowCount, int colCount,
            String text, int selStart, int selEnd) {
        addAccessibilityNodeV4(id, role, flags, label, value, hint,
                x, y, width, height, parent, row, col, rowCount, colCount,
                text, selStart, selEnd, "");
    }

    // Called from Go (via JNI) to register one accessible element with its
    // custom accessibility actions (pre-rebrand tracker #1025): declared widget actions with no
    // standard Android semantic (undo/redo, ...), encoded as
    // id U+001F label entries separated by U+001E ("" = none).
    static synchronized void addAccessibilityNodeV4(int id, int role, int flags,
            String label, String value, String hint,
            int x, int y, int width, int height,
            int parent, int row, int col, int rowCount, int colCount,
            String text, int selStart, int selEnd, String customActs) {
        addAccessibilityNodeV5(id, role, flags, label, value, hint,
                x, y, width, height, parent, row, col, rowCount, colCount,
                text, selStart, selEnd, customActs, "");
    }

    // Called from Go (via JNI) to register one accessible element with the
    // focused editor's visual-layout sidecar (pre-rebrand tracker #995): a window of visual
    // (soft-wrapped) line boundaries around the caret plus per-character
    // rectangles around the selection ("" = none). Consumed for legacy-
    // TalkBack LINE granularity and the character-location extra behind the
    // granular highlight/magnifier.
    static synchronized void addAccessibilityNodeV5(int id, int role, int flags,
            String label, String value, String hint,
            int x, int y, int width, int height,
            int parent, int row, int col, int rowCount, int colCount,
            String text, int selStart, int selEnd, String customActs,
            String textLayout) {
        sA11yData.add(new int[]{id, role, flags, x, y, width, height,
                parent, row, col, rowCount, colCount, selStart, selEnd});
        sA11yStrings.add(new String[]{
                label != null ? label : "",
                value != null ? value : "",
                hint != null ? hint : "",
                text != null ? text : "",
                customActs != null ? customActs : "",
                textLayout != null ? textLayout : ""});
    }

    // Called from Go (via JNI) after all nodes for this frame have been added.
    static synchronized void commitAccessibilityNodes() {
        // Cheap signature to avoid redundant UI work when nothing changed.
        StringBuilder sig = new StringBuilder();
        for (int i = 0; i < sA11yData.size(); i++) {
            int[] d = sA11yData.get(i);
            for (int v : d) {
                sig.append(v).append(',');
            }
            String[] s = sA11yStrings.get(i);
            sig.append(s[0]).append('\u0001').append(s[1]).append('\u0001')
               .append(s[2]).append('\u0001').append(s[3]).append('\u0001')
               .append(s[4]).append('\u0001').append(s[5]).append('|');
        }
        String newSig = sig.toString();
        if (newSig.equals(sA11ySignature)) {
            return;
        }
        sA11ySignature = newSig;

        // Snapshot for the UI thread; the staging lists are mutated from Go
        // threads.
        final java.util.List<int[]> snapData = new java.util.ArrayList<int[]>(sA11yData);
        final java.util.List<String[]> snapStrings = new java.util.ArrayList<String[]>(sA11yStrings);

        if (mA11yContainer == null) {
            return; // UI not ready yet; doSetupAccessibility applies the snapshot
        }
        mA11yContainer.post(new Runnable() {
            @Override
            public void run() {
                reconcileA11yNodes(snapData, snapStrings);
            }
        });
    }

    // Called from Go (via JNI) for screen-reader announcements (Toast,
    // Snackbar, bellui.AnnounceToScreenReader).
    static void announceAccessibility(final String text, boolean assertive) {
        goNativeActivity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                View target = mA11yContainer;
                if (target == null) {
                    target = goNativeActivity.getWindow().getDecorView();
                }
                target.announceForAccessibility(text);
            }
        });
    }

    // Applies the most recently committed snapshot; UI thread only.
    private static void applyA11ySnapshot() {
        final java.util.List<int[]> snapData;
        final java.util.List<String[]> snapStrings;
        synchronized (GoNativeActivity.class) {
            snapData = new java.util.ArrayList<int[]>(sA11yData);
            snapStrings = new java.util.ArrayList<String[]>(sA11yStrings);
        }
        reconcileA11yNodes(snapData, snapStrings);
    }

    private static String a11yClassName(int role) {
        switch (role) {
            case A11Y_ROLE_BUTTON:
            case A11Y_ROLE_LINK:
            case A11Y_ROLE_TAB:
            case A11Y_ROLE_SPIN:
            case A11Y_ROLE_MENUITEM:
                return "android.widget.Button";
            case A11Y_ROLE_IMAGE:
                return "android.widget.ImageView";
            case A11Y_ROLE_CHECKBOX:
                return "android.widget.CheckBox";
            case A11Y_ROLE_SWITCH:
                return "android.widget.Switch";
            case A11Y_ROLE_RADIO:
                return "android.widget.RadioButton";
            case A11Y_ROLE_TEXTFIELD:
            case A11Y_ROLE_TEXTAREA:
            case A11Y_ROLE_PASSWORD:
            case A11Y_ROLE_SEARCH:
                return "android.widget.EditText";
            case A11Y_ROLE_SLIDER:
                return "android.widget.SeekBar";
            case A11Y_ROLE_PROGRESS:
                return "android.widget.ProgressBar";
            case A11Y_ROLE_COMBO:
                return "android.widget.Spinner";
            default: // text, heading, list/tree items, cells
                return "android.widget.TextView";
        }
    }

    private static boolean a11yIsValueBearing(int role) {
        switch (role) {
            case A11Y_ROLE_TEXTFIELD:
            case A11Y_ROLE_TEXTAREA:
            case A11Y_ROLE_PASSWORD:
            case A11Y_ROLE_SEARCH:
            case A11Y_ROLE_SLIDER:
            case A11Y_ROLE_PROGRESS:
            case A11Y_ROLE_SPIN:
            case A11Y_ROLE_COMBO:
                return true;
        }
        return false;
    }

    private static boolean a11yIsTextual(int role) {
        switch (role) {
            case A11Y_ROLE_TEXT:
            case A11Y_ROLE_HEADING:
            case A11Y_ROLE_LISTITEM:
            case A11Y_ROLE_TREEITEM:
            case A11Y_ROLE_CELL:
                return true;
        }
        return false;
    }

    // Reconcile the per-node state records against the new snapshot IN PLACE,
    // keyed by nodeId, and re-derive the reading-order lists the provider
    // serves children from. No Views are created, moved or destroyed — the
    // provider answers TalkBack from these records on demand — so an update
    // can never invalidate the node ids TalkBack has cached (pre-rebrand tracker #1104), and its
    // accessibility focus survives value and position changes.
    // Must be called on the UI thread.
    private static void reconcileA11yNodes(java.util.List<int[]> data, java.util.List<String[]> strings) {
        if (mA11yContainer == null) {
            return;
        }
        java.util.HashSet<Integer> present = new java.util.HashSet<Integer>();
        mA11yChildOrder.clear();
        A11yProxy cursorMoved = null;
        boolean cursorRenamed = false;

        for (int i = 0; i < data.size(); i++) {
            int[] d = data.get(i);
            String[] s = strings.get(i);
            int nodeId = d[0];
            present.add(nodeId);

            A11yProxy p = mA11yProxies.get(nodeId);
            boolean isNew = p == null;
            if (isNew) {
                p = new A11yProxy(nodeId);
                mA11yProxies.put(nodeId, p);
            }

            boolean valueChanged = !isNew && (!p.label.equals(s[0]) || !p.value.equals(s[1]));
            boolean hadDoc = !isNew && a11yHasTextDoc(p);
            String oldText = p.text;
            int oldSel16 = p.selStart16, oldEnd16 = p.selEnd16;
            boolean wasFocused = !isNew && (p.flags & A11Y_FLAG_FOCUSED) != 0;
            // The same node with another label is another day: a calendar
            // keeps its cells when it turns the page.
            if ((d[2] & A11Y_FLAG_CURSOR) != 0) {
                boolean wasCursor = !isNew && (p.flags & A11Y_FLAG_CURSOR) != 0;
                cursorRenamed = wasCursor && !p.label.equals(s[0]);
                if (!wasCursor || cursorRenamed) {
                    cursorMoved = p;
                }
            }
            p.role = d[1];
            p.flags = d[2];
            p.label = s[0];
            p.value = s[1];
            p.hint = s[2];
            String acts = s.length > 4 ? s[4] : "";
            if (!acts.equals(p.customActs)) {
                p.customActs = acts;
                a11yParseCustomActs(p);
            }
            String layout = s.length > 5 ? s[5] : "";
            if (!layout.equals(p.textLayout)) {
                p.textLayout = layout;
                a11yParseTextLayout(p);
            }

            p.x = d[3];
            p.y = d[4];
            p.w = d[5];
            p.h = d[6];
            p.parentId = d[7];
            p.row = d[8];
            p.col = d[9];
            p.rowCount = d[10];
            p.colCount = d[11];

            // Editable-text document sync (pre-rebrand tracker #974 option D): converge the
            // optimistically-applied Java state onto widget truth and
            // synthesize the events TalkBack consumes — a diff of the old vs
            // new published state, the Compose model. Selection arrives as
            // rune offsets and is converted to UTF-16 against the new text.
            a11yReconcileTextDoc(p, d, s, isNew, hadDoc,
                    oldText, oldSel16, oldEnd16, wasFocused);

            // Slot the node into the reading order under its parent. Cells of
            // a virtualized grid nest under the grid node (pre-rebrand tracker #817) so TalkBack
            // associates their CollectionItemInfo with its CollectionInfo;
            // everything else is a child of the host root. The grid precedes
            // its cells on the wire, so its record exists when they resolve.
            java.util.ArrayList<Integer> siblings = mA11yChildOrder.get(a11yParentKey(p));
            if (siblings == null) {
                siblings = new java.util.ArrayList<Integer>();
                mA11yChildOrder.put(a11yParentKey(p), siblings);
            }
            siblings.add(nodeId);

            // Re-announce a changed value on an adjustable node via a
            // TARGETED state-description change: TalkBack speaks the new value
            // of the focused control, without re-reading the window. A plain
            // TYPE_WINDOW_CONTENT_CHANGED (no change type) would make TalkBack
            // announce the window's first element instead, and our spoofed
            // SeekBar is not re-announced natively on adjust.
            if (valueChanged && (p.flags & A11Y_FLAG_ADJUSTABLE) != 0
                    && Build.VERSION.SDK_INT >= 30) {
                AccessibilityEvent ev = AccessibilityEvent.obtain(
                        AccessibilityEvent.TYPE_WINDOW_CONTENT_CHANGED);
                ev.setContentChangeTypes(
                        AccessibilityEvent.CONTENT_CHANGE_TYPE_STATE_DESCRIPTION);
                a11ySendEvent(p, ev);
            }
        }

        // Drop records whose nodes disappeared from the tree.
        java.util.Iterator<java.util.Map.Entry<Integer, A11yProxy>> it = mA11yProxies.entrySet().iterator();
        while (it.hasNext()) {
            java.util.Map.Entry<Integer, A11yProxy> e = it.next();
            if (!present.contains(e.getKey())) {
                int gone = e.getKey().intValue();
                it.remove();
                if (gone == mA11yHoveredId) {
                    mA11yHoveredId = A11Y_NO_NODE;
                }
                if (gone == mA11yFocusedId) {
                    // The focused node left the tree (scrolled out of the
                    // realized window, dialog dismissed, ...): report the
                    // clear so TalkBack re-anchors and the in-scene focus
                    // ring (pre-rebrand tracker #759) is dropped.
                    mA11yFocusedId = A11Y_NO_NODE;
                    a11ySendEventFor(gone, AccessibilityEvent.obtain(
                            AccessibilityEvent.TYPE_VIEW_ACCESSIBILITY_FOCUS_CLEARED));
                    goNativeActivity.accessibilityFocusChanged(gone, false);
                }
            }
        }

        // One structural invalidation per commit: with no real child Views
        // the framework no longer notifies the accessibility layer of tree
        // changes for us, and TalkBack would keep serving stale nodes from
        // its cache. Commits are already change-gated by sA11ySignature, so
        // this fires only on real changes.
        AccessibilityEvent ev = AccessibilityEvent.obtain(
                AccessibilityEvent.TYPE_WINDOW_CONTENT_CHANGED);
        ev.setContentChangeTypes(AccessibilityEvent.CONTENT_CHANGE_TYPE_SUBTREE);
        a11ySendEventFor(AccessibilityNodeProvider.HOST_VIEW_ID, ev);

        // The focused widget moved its cursor to this node, such as a calendar
        // to a day: TalkBack follows input focus (#2113). Sent last, when the
        // tree it asks for is the new one.
        if (cursorMoved != null) {
            if (cursorMoved.nodeId == mA11yFocusedId && cursorRenamed) {
                // TalkBack is on the node already and would stay silent: take
                // it off, so that it reads the day the node now stands for.
                a11yPerformAction(mA11yContainer, cursorMoved.nodeId,
                        AccessibilityNodeInfo.ACTION_CLEAR_ACCESSIBILITY_FOCUS, null);
            }
            a11ySendEvent(cursorMoved, AccessibilityEvent.obtain(
                    AccessibilityEvent.TYPE_VIEW_FOCUSED));
        }
    }

    // The provider parent of a node: the grid it nests under (pre-rebrand tracker #817), or
    // A11Y_NO_NODE for a child of the host root.
    private static int a11yParentKey(A11yProxy p) {
        if (p.parentId != A11Y_NO_NODE) {
            A11yProxy pp = mA11yProxies.get(p.parentId);
            if (pp != null && pp.role == A11Y_ROLE_GRID) {
                return p.parentId;
            }
        }
        return A11Y_NO_NODE;
    }

    // Routes an accessibility event for a virtual node up the view parent
    // chain. Events MUST travel this path (not View.sendAccessibilityEvent,
    // which would re-stamp the host as the source): ViewRootImpl inspects
    // them to track the accessibility-focused virtual node, which is what
    // makes the framework's findFocus round-trips resolve to our provider —
    // the ExploreByTouchHelper event model.
    private static void a11ySendEventFor(int nodeId, AccessibilityEvent ev) {
        A11yHostView host = mA11yContainer;
        if (host == null || !host.isAttachedToWindow()) {
            return;
        }
        // Android throws "Accessibility off" for an event sent while no
        // service is on (#1653): the setup's first snapshot sent one at
        // every start of an app built with accessibility, and crashed it.
        if (!isAccessibilityEnabled()) {
            return;
        }
        ev.setPackageName(goNativeActivity.getPackageName());
        if (nodeId == AccessibilityNodeProvider.HOST_VIEW_ID) {
            ev.setSource(host);
        } else {
            ev.setSource(host, nodeId);
        }
        ViewParent parent = host.getParent();
        if (parent != null) {
            parent.requestSendAccessibilityEvent(host, ev);
        }
    }

    private static void a11ySendEvent(A11yProxy p, AccessibilityEvent ev) {
        a11ySendEventFor(p.nodeId, ev);
    }

    // -------------------------------------------------------------------------
    // Editable-text node protocol (pre-rebrand tracker #974 option D).
    //
    // A text-input node backed by the Go text seam publishes its live document
    // and selection and handles the platform editable-text actions itself:
    // granularity segments are resolved HERE (native UTF-16 +
    // java.text.BreakIterator = platform-exact semantics), the result is
    // applied to the proxy state optimistically and its events fired
    // immediately — performAccessibilityAction must answer synchronously while
    // the Go dispatch is queued (pre-rebrand tracker #973) — and the edit is sent to Go as rune
    // offsets, where it lands on the widget's gated, undo-recorded paths. The
    // per-frame reconcile then converges the optimistic state onto widget
    // truth, firing corrective events only on a real disagreement. Flutter and
    // Compose drive TalkBack the same way.
    // -------------------------------------------------------------------------

    private static boolean a11yIsTextInput(int role) {
        switch (role) {
            case A11Y_ROLE_TEXTFIELD:
            case A11Y_ROLE_TEXTAREA:
            case A11Y_ROLE_PASSWORD:
            case A11Y_ROLE_SEARCH:
                return true;
        }
        return false;
    }

    // A node carries the editable-text document when it is a text-input role
    // whose Go object implements the text seam (the wire selection is >= 0).
    private static boolean a11yHasTextDoc(A11yProxy p) {
        return a11yIsTextInput(p.role) && p.selStart16 >= 0;
    }

    // Read-only and disabled editors keep the document (select/copy/traverse)
    // but not the mutating actions.
    private static boolean a11yIsEditableDoc(A11yProxy p) {
        return a11yHasTextDoc(p) && (p.flags & A11Y_FLAG_TEXT_EDITABLE) != 0;
    }

    // Rune (code point) <-> UTF-16 offset conversion against a document. The
    // Go wire speaks runes; everything Android-side is UTF-16.
    private static int a11yUtf16FromRune(String text, int runeOff) {
        if (runeOff < 0) {
            return -1;
        }
        int runes = text.codePointCount(0, text.length());
        if (runeOff > runes) {
            runeOff = runes;
        }
        return text.offsetByCodePoints(0, runeOff);
    }

    private static int a11yRuneFromUtf16(String text, int off16) {
        if (off16 < 0) {
            return -1;
        }
        if (off16 > text.length()) {
            off16 = text.length();
        }
        return text.codePointCount(0, off16);
    }

    // Converge a proxy's document state onto the freshly published wire node
    // and synthesize TalkBack's events from the diff. Called from the
    // reconcile with the pre-update state captured. UI thread only.
    private static void a11yReconcileTextDoc(A11yProxy p, int[] d, String[] s,
            boolean isNew, boolean hadDoc,
            String oldText, int oldSel16, int oldEnd16, boolean wasFocused) {
        int selStartRune = d.length > 13 ? d[12] : -1;
        int selEndRune = d.length > 13 ? d[13] : -1;
        String newText = s.length > 3 ? s[3] : "";

        if (selStartRune < 0 || !a11yIsTextInput(p.role)) {
            p.text = "";
            p.selStart16 = -1;
            p.selEnd16 = -1;
            return;
        }

        p.text = newText;
        int ns = a11yUtf16FromRune(newText, selStartRune);
        int ne = a11yUtf16FromRune(newText, selEndRune);
        boolean textChanged = hadDoc && !oldText.equals(newText);
        boolean selChanged = false;
        if (!hadDoc) {
            p.selStart16 = ns;
            p.selEnd16 = ne;
        } else if (!textChanged
                && Math.min(oldSel16, oldEnd16) == Math.min(ns, ne)
                && Math.max(oldSel16, oldEnd16) == Math.max(ns, ne)) {
            // The widget agrees modulo direction: keep the RAW (possibly
            // reversed) optimistic selection so the anchor/cursor split of an
            // extend-backward traversal survives the round-trip — the wire
            // normalizes start <= end.
            p.selStart16 = oldSel16;
            p.selEnd16 = oldEnd16;
        } else {
            p.selStart16 = ns;
            p.selEnd16 = ne;
            selChanged = Math.min(oldSel16, oldEnd16) != Math.min(ns, ne)
                    || Math.max(oldSel16, oldEnd16) != Math.max(ns, ne);
        }

        boolean focusedNow = (p.flags & A11Y_FLAG_FOCUSED) != 0;
        if (textChanged) {
            a11ySendTextChanged(p, oldText, newText);
        }
        if ((textChanged || selChanged) && focusedNow) {
            a11ySendSelectionChanged(p);
        }
        // Announce input focus so TalkBack couples its editing UX (cursor
        // control menu, typing echo) to the field the keyboard is on — the
        // shadow EditText that used to provide this is hidden from
        // accessibility (pre-rebrand tracker #968).
        if (focusedNow && !wasFocused) {
            a11ySendEvent(p, AccessibilityEvent.obtain(AccessibilityEvent.TYPE_VIEW_FOCUSED));
        }
    }

    // TYPE_VIEW_TEXT_CHANGED from a surrogate-safe common prefix/suffix diff
    // of the old vs new document — TalkBack validates the arithmetic
    // (fromIndex + removed/added vs the texts) in UTF-16, so both strings and
    // the diff live entirely in Java.
    private static void a11ySendTextChanged(A11yProxy p, String oldText, String newText) {
        int oldLen = oldText.length(), newLen = newText.length();
        int max = Math.min(oldLen, newLen);
        int prefix = 0;
        while (prefix < max && oldText.charAt(prefix) == newText.charAt(prefix)) {
            prefix++;
        }
        // Never split a surrogate pair at the change boundary.
        if (prefix > 0 && prefix < max
                && Character.isHighSurrogate(oldText.charAt(prefix - 1))) {
            prefix--;
        }
        int suffix = 0;
        while (suffix < max - prefix
                && oldText.charAt(oldLen - 1 - suffix) == newText.charAt(newLen - 1 - suffix)) {
            suffix++;
        }
        if (suffix > 0 && suffix < max - prefix
                && Character.isLowSurrogate(oldText.charAt(oldLen - suffix))) {
            suffix--;
        }

        AccessibilityEvent ev = AccessibilityEvent.obtain(
                AccessibilityEvent.TYPE_VIEW_TEXT_CHANGED);
        ev.setBeforeText(oldText);
        ev.getText().add(newText);
        ev.setFromIndex(prefix);
        ev.setRemovedCount(oldLen - prefix - suffix);
        ev.setAddedCount(newLen - prefix - suffix);
        if (p.role == A11Y_ROLE_PASSWORD) {
            ev.setPassword(true);
        }
        a11ySendEvent(p, ev);
    }

    private static void a11ySendSelectionChanged(A11yProxy p) {
        AccessibilityEvent ev = AccessibilityEvent.obtain(
                AccessibilityEvent.TYPE_VIEW_TEXT_SELECTION_CHANGED);
        ev.getText().add(p.text);
        ev.setItemCount(p.text.length());
        ev.setFromIndex(Math.min(p.selStart16, p.selEnd16));
        ev.setToIndex(Math.max(p.selStart16, p.selEnd16));
        if (p.role == A11Y_ROLE_PASSWORD) {
            ev.setPassword(true);
        }
        a11ySendEvent(p, ev);
    }

    private static void a11ySendTraversed(A11yProxy p, boolean forward,
            int granularity, int segStart, int segEnd) {
        AccessibilityEvent ev = AccessibilityEvent.obtain(
                AccessibilityEvent.TYPE_VIEW_TEXT_TRAVERSED_AT_MOVEMENT_GRANULARITY);
        ev.getText().add(p.text);
        ev.setFromIndex(segStart);
        ev.setToIndex(segEnd);
        ev.setMovementGranularity(granularity);
        ev.setAction(forward
                ? AccessibilityNodeInfo.ACTION_NEXT_AT_MOVEMENT_GRANULARITY
                : AccessibilityNodeInfo.ACTION_PREVIOUS_AT_MOVEMENT_GRANULARITY);
        if (p.role == A11Y_ROLE_PASSWORD) {
            ev.setPassword(true);
        }
        a11ySendEvent(p, ev);
    }

    // Store the (raw, possibly reversed) selection optimistically and send it
    // to the widget as rune offsets; the widget clamps and normalizes.
    private static void a11yApplySelection(A11yProxy p, int s16, int e16) {
        p.selStart16 = s16;
        p.selEnd16 = e16;
        goNativeActivity.accessibilityTextAction(p.nodeId, A11Y_TEXTACT_SET_SELECTION,
                a11yRuneFromUtf16(p.text, s16), a11yRuneFromUtf16(p.text, e16), "");
    }

    // ACTION_SET_SELECTION: explicit offsets from the service (TalkBack's
    // cursor-control menu, and modern TalkBack's self-computed LINE
    // traversal). Absent/negative arguments clear the selection, collapsing
    // to the current cursor.
    private static boolean a11ySetSelection(A11yProxy p, Bundle args) {
        if (!a11yHasTextDoc(p)) {
            return false;
        }
        int s = -1, e = -1;
        if (args != null) {
            s = args.getInt(AccessibilityNodeInfo.ACTION_ARGUMENT_SELECTION_START_INT, -1);
            e = args.getInt(AccessibilityNodeInfo.ACTION_ARGUMENT_SELECTION_END_INT, -1);
        }
        int len = p.text.length();
        if (s < 0 && e < 0) {
            s = e = Math.max(0, Math.min(p.selEnd16, len));
        } else {
            if (e < 0) {
                e = s;
            }
            s = Math.max(0, Math.min(s, len));
            e = Math.max(0, Math.min(e, len));
        }
        a11yApplySelection(p, s, e);
        a11ySendSelectionChanged(p);
        return true;
    }

    // NEXT/PREVIOUS_AT_MOVEMENT_GRANULARITY: the View.java traversal model —
    // the free cursor is the selection end; forward moves it to the segment
    // end, backward to the segment start; extending keeps the anchor. Returns
    // false at the document edge so TalkBack knows it hit the boundary.
    private static boolean a11yTraverse(A11yProxy p, Bundle args, boolean forward) {
        if (!a11yHasTextDoc(p) || args == null) {
            return false;
        }
        int granularity = args.getInt(
                AccessibilityNodeInfo.ACTION_ARGUMENT_MOVEMENT_GRANULARITY_INT);
        boolean extend = args.getBoolean(
                AccessibilityNodeInfo.ACTION_ARGUMENT_EXTEND_SELECTION_BOOLEAN, false);
        String text = p.text;
        int current = p.selEnd16 < 0 ? (forward ? 0 : text.length())
                : Math.max(0, Math.min(p.selEnd16, text.length()));
        int[] seg = null;
        if (granularity == AccessibilityNodeInfo.MOVEMENT_GRANULARITY_LINE) {
            // Visual (soft-wrapped) lines from the focused editor's layout
            // sidecar (pre-rebrand tracker #995) — what legacy TalkBack (< ~14, no self-computed
            // soft-wrap LINE) needs for per-visual-line traversal. Outside
            // the sidecar's window this stays null and the logical
            // (paragraph) fallback below answers, as before.
            seg = a11yVisualLineSegment(p, current, forward);
        }
        if (seg == null) {
            seg = forward ? a11ySegmentAfter(text, current, granularity)
                    : a11ySegmentBefore(text, current, granularity);
        }
        if (seg == null) {
            return false;
        }
        int target = forward ? seg[1] : seg[0];
        int selStart, selEnd;
        if (extend) {
            selStart = p.selStart16 < 0 ? current : p.selStart16;
            selEnd = target;
        } else {
            selStart = selEnd = target;
        }
        a11yApplySelection(p, selStart, selEnd);
        // Compose's ordering: the selection change first, then the traversal
        // event TalkBack speaks the segment from.
        a11ySendSelectionChanged(p);
        a11ySendTraversed(p, forward, granularity, seg[0], seg[1]);
        return true;
    }

    // ACTION_SET_TEXT: whole-document replace; the caret lands at the end,
    // matching TextView.
    private static boolean a11ySetText(A11yProxy p, Bundle args) {
        if (!a11yIsEditableDoc(p)) {
            return false;
        }
        CharSequence cs = args != null ? args.getCharSequence(
                AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE) : null;
        String newText = cs != null ? cs.toString() : "";
        String oldText = p.text;
        p.text = newText;
        p.selStart16 = newText.length();
        p.selEnd16 = newText.length();
        goNativeActivity.accessibilityTextAction(p.nodeId, A11Y_TEXTACT_SET_TEXT,
                0, 0, newText);
        a11ySendTextChanged(p, oldText, newText);
        a11ySendSelectionChanged(p);
        return true;
    }

    // ACTION_COPY / ACTION_CUT: the selected document range through the system
    // clipboard. Never offered on a password node (the document is the mask,
    // but the gesture must not pretend to copy the secret either).
    private static boolean a11yCopy(A11yProxy p, boolean cut) {
        if (!a11yHasTextDoc(p) || p.role == A11Y_ROLE_PASSWORD) {
            return false;
        }
        if (cut && !a11yIsEditableDoc(p)) {
            return false;
        }
        int len = p.text.length();
        int s = Math.max(0, Math.min(Math.min(p.selStart16, p.selEnd16), len));
        int e = Math.max(0, Math.min(Math.max(p.selStart16, p.selEnd16), len));
        if (s == e) {
            return false;
        }
        android.content.ClipboardManager cm = (android.content.ClipboardManager)
                goNativeActivity.getSystemService(Context.CLIPBOARD_SERVICE);
        if (cm == null) {
            return false;
        }
        cm.setPrimaryClip(android.content.ClipData.newPlainText("text", p.text.substring(s, e)));
        if (cut) {
            int rs = a11yRuneFromUtf16(p.text, s);
            int re = a11yRuneFromUtf16(p.text, e);
            String oldText = p.text;
            p.text = p.text.substring(0, s) + p.text.substring(e);
            p.selStart16 = s;
            p.selEnd16 = s;
            goNativeActivity.accessibilityTextAction(p.nodeId, A11Y_TEXTACT_REPLACE,
                    rs, re, "");
            a11ySendTextChanged(p, oldText, p.text);
            a11ySendSelectionChanged(p);
        }
        return true;
    }

    // ACTION_PASTE: replace the current selection (or insert at the caret)
    // with the clipboard text. The Go side's insert primitive replaces the
    // widget's own live selection, which the per-frame sync keeps equal to the
    // optimistic one here.
    private static boolean a11yPaste(A11yProxy p) {
        if (!a11yIsEditableDoc(p)) {
            return false;
        }
        android.content.ClipboardManager cm = (android.content.ClipboardManager)
                goNativeActivity.getSystemService(Context.CLIPBOARD_SERVICE);
        if (cm == null) {
            return false;
        }
        android.content.ClipData clip = cm.getPrimaryClip();
        if (clip == null || clip.getItemCount() == 0) {
            return false;
        }
        CharSequence cs = clip.getItemAt(0).coerceToText(goNativeActivity);
        if (cs == null) {
            return false;
        }
        String ins = cs.toString();
        int len = p.text.length();
        int s = Math.max(0, Math.min(Math.min(p.selStart16, p.selEnd16), len));
        int e = Math.max(0, Math.min(Math.max(p.selStart16, p.selEnd16), len));
        String oldText = p.text;
        p.text = p.text.substring(0, s) + ins + p.text.substring(e);
        p.selStart16 = s + ins.length();
        p.selEnd16 = p.selStart16;
        goNativeActivity.accessibilityTextAction(p.nodeId, A11Y_TEXTACT_INSERT,
                0, 0, ins);
        a11ySendTextChanged(p, oldText, p.text);
        a11ySendSelectionChanged(p);
        return true;
    }

    // Granularity segment iterators, ported from AOSP View.java's
    // AccessibilityIterators so segment semantics match a real TextView:
    // character and word via java.text.BreakIterator, paragraph on newline
    // boundaries. LINE means the LOGICAL (newline-delimited) line — the
    // contract's line semantics; modern TalkBack computes soft-wrap LINE
    // itself via node refresh + ACTION_SET_SELECTION — and PAGE has no layout
    // here, so both resolve as paragraph. Returns {start, end} in UTF-16
    // units, or null at the document edge / unsupported granularity.
    private static int[] a11ySegmentAfter(String text, int offset, int granularity) {
        switch (granularity) {
            case AccessibilityNodeInfo.MOVEMENT_GRANULARITY_CHARACTER:
                return a11yCharSegment(text, offset, true);
            case AccessibilityNodeInfo.MOVEMENT_GRANULARITY_WORD:
                return a11yWordSegment(text, offset, true);
            case AccessibilityNodeInfo.MOVEMENT_GRANULARITY_LINE:
            case AccessibilityNodeInfo.MOVEMENT_GRANULARITY_PARAGRAPH:
            case AccessibilityNodeInfo.MOVEMENT_GRANULARITY_PAGE:
                return a11yParagraphSegment(text, offset, true);
        }
        return null;
    }

    private static int[] a11ySegmentBefore(String text, int offset, int granularity) {
        switch (granularity) {
            case AccessibilityNodeInfo.MOVEMENT_GRANULARITY_CHARACTER:
                return a11yCharSegment(text, offset, false);
            case AccessibilityNodeInfo.MOVEMENT_GRANULARITY_WORD:
                return a11yWordSegment(text, offset, false);
            case AccessibilityNodeInfo.MOVEMENT_GRANULARITY_LINE:
            case AccessibilityNodeInfo.MOVEMENT_GRANULARITY_PARAGRAPH:
            case AccessibilityNodeInfo.MOVEMENT_GRANULARITY_PAGE:
                return a11yParagraphSegment(text, offset, false);
        }
        return null;
    }

    private static int[] a11yCharSegment(String text, int offset, boolean forward) {
        int len = text.length();
        if (len <= 0) {
            return null;
        }
        java.text.BreakIterator it = java.text.BreakIterator.getCharacterInstance();
        it.setText(text);
        if (forward) {
            if (offset >= len) {
                return null;
            }
            int start = Math.max(offset, 0);
            while (!it.isBoundary(start)) {
                start = it.following(start);
                if (start == java.text.BreakIterator.DONE) {
                    return null;
                }
            }
            int end = it.following(start);
            if (end == java.text.BreakIterator.DONE) {
                return null;
            }
            return new int[]{start, end};
        }
        if (offset <= 0) {
            return null;
        }
        int end = Math.min(offset, len);
        while (!it.isBoundary(end)) {
            end = it.preceding(end);
            if (end == java.text.BreakIterator.DONE) {
                return null;
            }
        }
        int start = it.preceding(end);
        if (start == java.text.BreakIterator.DONE) {
            return null;
        }
        return new int[]{start, end};
    }

    private static boolean a11yIsWordChar(String text, int index) {
        if (index < 0 || index >= text.length()) {
            return false;
        }
        return Character.isLetterOrDigit(text.codePointAt(index));
    }

    private static boolean a11yIsWordStart(String text, int index) {
        return a11yIsWordChar(text, index)
                && (index == 0 || !a11yIsWordChar(text, index - 1));
    }

    private static boolean a11yIsWordEnd(String text, int index) {
        return index > 0 && a11yIsWordChar(text, index - 1)
                && (index == text.length() || !a11yIsWordChar(text, index));
    }

    private static int[] a11yWordSegment(String text, int offset, boolean forward) {
        int len = text.length();
        if (len <= 0) {
            return null;
        }
        java.text.BreakIterator it = java.text.BreakIterator.getWordInstance();
        it.setText(text);
        if (forward) {
            if (offset >= len) {
                return null;
            }
            int start = Math.max(offset, 0);
            while (!a11yIsWordChar(text, start) && !a11yIsWordStart(text, start)) {
                start = it.following(start);
                if (start == java.text.BreakIterator.DONE) {
                    return null;
                }
            }
            int end = it.following(start);
            if (end == java.text.BreakIterator.DONE || !a11yIsWordEnd(text, end)) {
                return null;
            }
            return new int[]{start, end};
        }
        if (offset <= 0) {
            return null;
        }
        int end = Math.min(offset, len);
        while (end > 0 && !a11yIsWordChar(text, end - 1) && !a11yIsWordEnd(text, end)) {
            end = it.preceding(end);
            if (end == java.text.BreakIterator.DONE) {
                return null;
            }
        }
        int start = it.preceding(end);
        if (start == java.text.BreakIterator.DONE || !a11yIsWordStart(text, start)) {
            return null;
        }
        return new int[]{start, end};
    }

    private static boolean a11yIsParaStart(String text, int index) {
        return text.charAt(index) != '\n'
                && (index == 0 || text.charAt(index - 1) == '\n');
    }

    private static boolean a11yIsParaEnd(String text, int index) {
        return index > 0 && text.charAt(index - 1) != '\n'
                && (index == text.length() || text.charAt(index) == '\n');
    }

    private static int[] a11yParagraphSegment(String text, int offset, boolean forward) {
        int len = text.length();
        if (len <= 0) {
            return null;
        }
        if (forward) {
            if (offset >= len) {
                return null;
            }
            int start = Math.max(offset, 0);
            while (start < len && text.charAt(start) == '\n' && !a11yIsParaStart(text, start)) {
                start++;
            }
            if (start >= len) {
                return null;
            }
            int end = start + 1;
            while (end < len && !a11yIsParaEnd(text, end)) {
                end++;
            }
            return new int[]{start, end};
        }
        if (offset <= 0) {
            return null;
        }
        int end = Math.min(offset, len);
        while (end > 0 && text.charAt(end - 1) == '\n' && !a11yIsParaEnd(text, end)) {
            end--;
        }
        if (end <= 0) {
            return null;
        }
        int start = end - 1;
        while (start > 0 && !a11yIsParaStart(text, start)) {
            start--;
        }
        return new int[]{start, end};
    }

    // Parses a proxy's encoded custom-action wire string (pre-rebrand tracker #1025) — Go registry
    // id U+001F localized label, entries separated by U+001E — into the parsed
    // arrays the delegate registers from. Malformed entries are skipped; no
    // valid entries leaves the arrays null (no custom actions).
    private static void a11yParseCustomActs(A11yProxy p) {
        if (p.customActs.isEmpty()) {
            p.customIds = null;
            p.customLabels = null;
            return;
        }
        String[] entries = p.customActs.split(String.valueOf((char) 0x1e), -1);
        int[] ids = new int[entries.length];
        String[] labels = new String[entries.length];
        int n = 0;
        for (String e : entries) {
            int sep = e.indexOf((char) 0x1f);
            if (sep <= 0) {
                continue;
            }
            try {
                ids[n] = Integer.parseInt(e.substring(0, sep));
            } catch (NumberFormatException ex) {
                continue;
            }
            labels[n] = e.substring(sep + 1);
            n++;
        }
        if (n == 0) {
            p.customIds = null;
            p.customLabels = null;
            return;
        }
        p.customIds = java.util.Arrays.copyOf(ids, n);
        p.customLabels = java.util.Arrays.copyOf(labels, n);
    }

    // Parses the visual-layout sidecar (pre-rebrand tracker #995) into the proxy's consumable
    // forms. Wire format (see the Go encoder mobileA11yTextLayout):
    //   "L:b0,b1,..."               visual-line boundary offsets (UTF-16)
    //   "\nC:start16:x,y,w,h;-;..." per-char rects in container px, '-' = none
    private static void a11yParseTextLayout(A11yProxy p) {
        p.lineBounds16 = null;
        p.charLocStart16 = -1;
        p.charLocRects = null;
        if (p.textLayout.isEmpty()) {
            return;
        }
        for (String section : p.textLayout.split("\n", -1)) {
            try {
                if (section.startsWith("L:")) {
                    String[] parts = section.substring(2).split(",", -1);
                    int[] bounds = new int[parts.length];
                    for (int i = 0; i < parts.length; i++) {
                        bounds[i] = Integer.parseInt(parts[i]);
                    }
                    if (bounds.length >= 2) {
                        p.lineBounds16 = bounds;
                    }
                } else if (section.startsWith("C:")) {
                    int colon = section.indexOf(':', 2);
                    if (colon < 0) {
                        continue;
                    }
                    int start = Integer.parseInt(section.substring(2, colon));
                    String body = section.substring(colon + 1);
                    if (body.isEmpty()) {
                        continue;
                    }
                    String[] entries = body.split(";", -1);
                    float[] rects = new float[entries.length * 4];
                    for (int i = 0; i < entries.length; i++) {
                        String e = entries[i];
                        if (e.equals("-")) {
                            rects[i * 4] = Float.NaN;
                            continue;
                        }
                        String[] c = e.split(",", -1);
                        if (c.length != 4) {
                            rects[i * 4] = Float.NaN;
                            continue;
                        }
                        for (int j = 0; j < 4; j++) {
                            rects[i * 4 + j] = Integer.parseInt(c[j]);
                        }
                    }
                    p.charLocStart16 = start;
                    p.charLocRects = rects;
                }
            } catch (NumberFormatException ex) {
                // A malformed section is dropped; the consumers fall back.
            }
        }
    }

    // Visual (soft-wrapped) LINE segment from the sidecar's boundary window
    // (pre-rebrand tracker #995), mirroring AOSP LineTextSegmentIterator semantics over the
    // covered range: line i of the window is [b[i], b[i+1]). Returns null
    // when the node carries no sidecar, the offset walks outside the covered
    // window, or the walk leaves the window — the caller then falls back to
    // logical (paragraph) lines, the before pre-rebrand tracker #995 behavior; at a genuine
    // document edge that fallback reports the edge identically.
    private static int[] a11yVisualLineSegment(A11yProxy p, int offset, boolean forward) {
        int[] b = p.lineBounds16;
        if (b == null || b.length < 2) {
            return null;
        }
        int lines = b.length - 1;
        if (offset < b[0] || offset > b[lines]) {
            return null;
        }
        // The window line containing offset: the last i with b[i] <= offset.
        int line = 0;
        while (line + 1 < lines && b[line + 1] <= offset) {
            line++;
        }
        if (forward) {
            // The line containing offset, unless the offset already sits at
            // its end — then the next one (the View.java iterator model).
            if (offset >= b[line + 1]) {
                line++;
            }
            if (line >= lines) {
                return null;
            }
            return new int[]{b[line], b[line + 1]};
        }
        if (offset <= b[line]) {
            line--;
        }
        if (line < 0) {
            return null;
        }
        return new int[]{b[line], b[line + 1]};
    }

    // -------------------------------------------------------------------------
    // Virtual-node provider (pre-rebrand tracker #1104): builds AccessibilityNodeInfos, performs
    // actions and maps touch-exploration hovers for the records behind the
    // host View. All callbacks arrive on the UI thread.
    // -------------------------------------------------------------------------

    // Builds the node for one virtual id (or the host root). With no real
    // View behind a node, every framework default a View used to supply
    // (package, bounds, visibility, parent/child links, focus bookkeeping) is
    // set here alongside the role/state properties.
    private static AccessibilityNodeInfo a11yCreateNodeInfo(A11yHostView host, int virtualViewId) {
        if (virtualViewId == AccessibilityNodeProvider.HOST_VIEW_ID) {
            AccessibilityNodeInfo info = AccessibilityNodeInfo.obtain(host);
            host.onInitializeAccessibilityNodeInfo(info);
            java.util.ArrayList<Integer> roots = mA11yChildOrder.get(A11Y_NO_NODE);
            if (roots != null) {
                for (int i = 0; i < roots.size(); i++) {
                    info.addChild(host, roots.get(i).intValue());
                }
            }
            return info;
        }
        A11yProxy p = mA11yProxies.get(virtualViewId);
        if (p == null) {
            return null;
        }
        AccessibilityNodeInfo info = AccessibilityNodeInfo.obtain(host, virtualViewId);
        info.setPackageName(goNativeActivity.getPackageName());
        info.setVisibleToUser(true);
        if (Build.VERSION.SDK_INT >= 30) {
            // A real View inherited importance from the hierarchy; a virtual
            // node must claim it or TalkBack filters it out.
            info.setImportantForAccessibility(true);
        }
        int parentKey = a11yParentKey(p);
        if (parentKey == A11Y_NO_NODE) {
            info.setParent(host);
        } else {
            info.setParent(host, parentKey);
        }
        // The wire carries container-relative px; the node contract wants
        // screen coordinates.
        int[] loc = new int[2];
        host.getLocationOnScreen(loc);
        info.setBoundsInScreen(new Rect(loc[0] + p.x, loc[1] + p.y,
                loc[0] + p.x + p.w, loc[1] + p.y + p.h));
        if (p.role == A11Y_ROLE_GRID) {
            // The grid serves its realized cells as children (pre-rebrand tracker #817).
            java.util.ArrayList<Integer> cells = mA11yChildOrder.get(p.nodeId);
            if (cells != null) {
                for (int i = 0; i < cells.size(); i++) {
                    info.addChild(host, cells.get(i).intValue());
                }
            }
        }
        // Accessibility focus is tracked here, not by the framework (which
        // only tracks it for real Views).
        if (virtualViewId == mA11yFocusedId) {
            info.setAccessibilityFocused(true);
            info.addAction(AccessibilityNodeInfo.ACTION_CLEAR_ACCESSIBILITY_FOCUS);
        } else {
            info.setAccessibilityFocused(false);
            info.addAction(AccessibilityNodeInfo.ACTION_ACCESSIBILITY_FOCUS);
        }
        a11yPopulateNodeInfo(p, info);
        return info;
    }

    // Populates one virtual node's role/state/text/action properties from its
    // record — the former per-View delegate's onInitializeAccessibilityNodeInfo,
    // reading the same live fields.
    private static void a11yPopulateNodeInfo(A11yProxy p, AccessibilityNodeInfo info) {
        final int role = p.role, flags = p.flags;
        final String label = p.label, value = p.value, hint = p.hint;
        info.setClassName(a11yClassName(role));

        final boolean textDoc = a11yHasTextDoc(p);
        if (textDoc) {
            // Editable-text node (pre-rebrand tracker #974 option D): the document is
            // the node text — contentDescription would override it
            // on an EditText — and the placeholder label speaks as
            // hintText, the TextView convention.
            info.setText(p.text);
            String placeholder = !hint.isEmpty() ? hint : label;
            if (!placeholder.isEmpty() && Build.VERSION.SDK_INT >= 26) {
                info.setHintText(placeholder);
                info.setShowingHintText(p.text.isEmpty());
            }
        } else if (a11yIsTextual(role)) {
            // Text content speaks as text; contentDescription would
            // double-announce it.
            info.setText(label.isEmpty() ? value : label);
        } else if (a11yIsValueBearing(role)) {
            info.setText(value);
            info.setContentDescription(label);
        } else if (!value.isEmpty()) {
            info.setContentDescription(label.isEmpty() ? value : label + ", " + value);
        } else {
            info.setContentDescription(label);
        }

        info.setEnabled((flags & A11Y_FLAG_DISABLED) == 0);
        info.setSelected((flags & A11Y_FLAG_SELECTED) != 0);
        if ((flags & A11Y_FLAG_CHECKABLE) != 0) {
            boolean checked = (flags & A11Y_FLAG_CHECKED) != 0;
            info.setCheckable(true);
            info.setChecked(checked);
            if (Build.VERSION.SDK_INT >= 30) {
                // TalkBack reliably announces the checked state but
                // stays silent for unchecked on spoofed class names;
                // spell the state out explicitly.
                info.setStateDescription(checked ? "checked" : "not checked");
            }
        }
        if (role == A11Y_ROLE_PASSWORD) {
            info.setPassword(true);
        }
        if (role == A11Y_ROLE_HEADING && Build.VERSION.SDK_INT >= 28) {
            info.setHeading(true);
        }
        if (!textDoc && !hint.isEmpty() && Build.VERSION.SDK_INT >= 26) {
            info.setHintText(hint);
        }
        if ((flags & A11Y_FLAG_CURSOR) != 0) {
            info.setFocusable(true);
            info.setFocused(true);
        }
        if (textDoc) {
            // Editable-text protocol (pre-rebrand tracker #974 option D): declare the
            // selection, every movement granularity — LINE included;
            // modern TalkBack resolves soft-wrap lines itself via
            // refresh + ACTION_SET_SELECTION, older falls back to
            // our paragraph handling — and the text actions gated
            // the way TextView gates them. TalkBack couples the
            // whole editing UX to isFocused(), which mirrors the
            // canvas keyboard focus.
            final int len = p.text.length();
            final int selS = Math.max(0,
                    Math.min(Math.min(p.selStart16, p.selEnd16), len));
            final int selE = Math.max(0,
                    Math.min(Math.max(p.selStart16, p.selEnd16), len));
            info.setFocusable(true);
            info.setFocused((flags & A11Y_FLAG_FOCUSED) != 0);
            info.setMultiLine(role == A11Y_ROLE_TEXTAREA);
            info.setTextSelection(selS, selE);
            // Advertise per-character geometry (pre-rebrand tracker #995): TalkBack's
            // granular highlight/magnifier requests it through
            // addExtraDataToAccessibilityNodeInfo below, served
            // from the sidecar the focused editor publishes.
            if (Build.VERSION.SDK_INT >= 26) {
                info.setAvailableExtraData(java.util.Collections.singletonList(
                        AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_KEY));
            }
            info.setMovementGranularities(
                    AccessibilityNodeInfo.MOVEMENT_GRANULARITY_CHARACTER
                    | AccessibilityNodeInfo.MOVEMENT_GRANULARITY_WORD
                    | AccessibilityNodeInfo.MOVEMENT_GRANULARITY_LINE
                    | AccessibilityNodeInfo.MOVEMENT_GRANULARITY_PARAGRAPH
                    | AccessibilityNodeInfo.MOVEMENT_GRANULARITY_PAGE);
            info.addAction(AccessibilityNodeInfo.ACTION_NEXT_AT_MOVEMENT_GRANULARITY);
            info.addAction(AccessibilityNodeInfo.ACTION_PREVIOUS_AT_MOVEMENT_GRANULARITY);
            info.addAction(AccessibilityNodeInfo.ACTION_SET_SELECTION);
            if (selS != selE && role != A11Y_ROLE_PASSWORD) {
                info.addAction(AccessibilityNodeInfo.ACTION_COPY);
            }
            if ((flags & A11Y_FLAG_TEXT_EDITABLE) != 0) {
                info.setEditable(true);
                info.addAction(AccessibilityNodeInfo.ACTION_SET_TEXT);
                info.addAction(AccessibilityNodeInfo.ACTION_PASTE);
                if (selS != selE && role != A11Y_ROLE_PASSWORD) {
                    info.addAction(AccessibilityNodeInfo.ACTION_CUT);
                }
            }
        }
        if (role == A11Y_ROLE_GRID) {
            // Virtualized grid container (pre-rebrand tracker #817): report the FULL
            // logical extent (the walk realizes only the visible
            // window), so TalkBack announces "row R of N" against
            // the real collection size, and accept
            // ACTION_SCROLL_TO_POSITION as the bring-into-view
            // path. The container itself is not a reading stop —
            // no text/description — TalkBack still reads its
            // CollectionInfo from the cells nested inside.
            info.setClassName("android.widget.GridView");
            info.setCollectionInfo(AccessibilityNodeInfo.CollectionInfo.obtain(
                    p.rowCount, p.colCount, false));
            info.setText(null);
            info.setContentDescription(null);
            if (Build.VERSION.SDK_INT >= 23) {
                info.addAction(AccessibilityNodeInfo.AccessibilityAction
                        .ACTION_SCROLL_TO_POSITION);
            }
        }
        if (p.row >= 0) {
            // A cell of a virtualized grid: its display coordinates
            // within the collection (pre-rebrand tracker #817).
            info.setCollectionItemInfo(AccessibilityNodeInfo.CollectionItemInfo.obtain(
                    p.row, 1, Math.max(p.col, 0), 1, false));
        }

        if ((flags & A11Y_FLAG_PRESSABLE) != 0) {
            info.setClickable(true);
            info.addAction(AccessibilityNodeInfo.ACTION_CLICK);
        }
        if ((flags & A11Y_FLAG_ADJUSTABLE) != 0) {
            // TalkBack treats a node as an adjustable "seek control"
            // (swipe up/down to increment/decrement) only when it
            // reports BOTH a SeekBar class name AND RangeInfo. A slider
            // role supplies the class name for free, but other
            // adjustable widgets (the TimePicker hour/minute fields,
            // reported as tabs) do not, so force it here; and no role
            // supplied RangeInfo, which is why every adjustable widget
            // — including plain Slider — was previously stuck (swipe
            // up/down fell through to the reading-control, e.g. speech
            // rate, instead of the widget). The bounds are a
            // placeholder: the spoken value comes from the
            // text/contentDescription set above and the real
            // increment/decrement runs in Go (ACTION_SCROLL_FORWARD/
            // BACKWARD -> A11Y_ACTION_INCREMENT/DECREMENT). (pre-rebrand tracker #796)
            info.setClassName("android.widget.SeekBar");
            info.addAction(AccessibilityNodeInfo.ACTION_SCROLL_FORWARD);
            info.addAction(AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD);
            info.setRangeInfo(AccessibilityNodeInfo.RangeInfo.obtain(
                    AccessibilityNodeInfo.RangeInfo.RANGE_TYPE_PERCENT,
                    0f, 100f, 50f));
            // The RangeInfo above only exists to unlock the adjust
            // gesture; its bounds are a placeholder. Speak the widget's
            // real value through stateDescription — TalkBack announces
            // that instead of the placeholder "50 percent" — and clear
            // the text/contentDescription set earlier so the value is
            // not announced twice. (pre-rebrand tracker #796)
            if (Build.VERSION.SDK_INT >= 30) {
                info.setStateDescription(value.isEmpty() ? label : value);
                info.setText(null);
                info.setContentDescription(null);
            }
        } else if ((flags & A11Y_FLAG_SCROLLABLE) != 0) {
            // Inside a scroll area: expose the two-finger / scroll
            // gesture so TalkBack can page the scroller (pre-rebrand tracker #762).
            info.setScrollable(true);
            info.addAction(AccessibilityNodeInfo.ACTION_SCROLL_FORWARD);
            info.addAction(AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD);
        }
        if ((flags & A11Y_FLAG_LONGPRESSABLE) != 0) {
            info.setLongClickable(true);
            info.addAction(AccessibilityNodeInfo.ACTION_LONG_CLICK);
        }
        if ((flags & A11Y_FLAG_DISMISSABLE) != 0) {
            info.addAction(AccessibilityNodeInfo.ACTION_DISMISS);
        }
        // Custom accessibility actions (pre-rebrand tracker #1025): declared widget
        // actions with no standard Android semantic (undo/redo on
        // an editor, ...), listed by TalkBack in its actions menu
        // with their localized labels.
        if (p.customIds != null && Build.VERSION.SDK_INT >= 21) {
            for (int i = 0; i < p.customIds.length; i++) {
                info.addAction(new AccessibilityNodeInfo.AccessibilityAction(
                        A11Y_CUSTOM_ACTION_BASE + p.customIds[i],
                        p.customLabels[i]));
            }
        }
    }

    // Serves EXTRA_DATA_TEXT_CHARACTER_LOCATION_KEY (pre-rebrand tracker #995): the
    // per-character screen rectangles TalkBack's granular
    // highlight/magnifier asks for. The request is synchronous on
    // the UI thread while the Go dispatch is queued, so it is
    // answered from the sidecar cache the focused editor pushes
    // per frame — chars outside the cached window (or scrolled
    // out of the viewport) answer null rects and TalkBack falls
    // back to the element bounds for them.
    private static void a11yAddExtraData(int virtualViewId, AccessibilityNodeInfo info,
            String extraDataKey, Bundle arguments) {
        A11yProxy p = mA11yProxies.get(virtualViewId);
        if (p == null || Build.VERSION.SDK_INT < 26
                || !AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_KEY
                        .equals(extraDataKey)
                || arguments == null) {
            return;
        }
        int start = arguments.getInt(AccessibilityNodeInfo
                .EXTRA_DATA_TEXT_CHARACTER_LOCATION_ARG_START_INDEX, -1);
        int length = arguments.getInt(AccessibilityNodeInfo
                .EXTRA_DATA_TEXT_CHARACTER_LOCATION_ARG_LENGTH, -1);
        if (start < 0 || length <= 0) {
            return;
        }
        android.graphics.RectF[] rects = new android.graphics.RectF[length];
        float[] cache = p.charLocRects;
        if (cache != null) {
            int[] loc = new int[2];
            if (mA11yContainer != null) {
                // Cache rects are container px; the extra-data
                // contract wants screen coordinates.
                mA11yContainer.getLocationOnScreen(loc);
            }
            int cached = cache.length / 4;
            for (int i = 0; i < length; i++) {
                int ci = start + i - p.charLocStart16;
                if (ci < 0 || ci >= cached || Float.isNaN(cache[ci * 4])) {
                    continue;
                }
                float x = cache[ci * 4] + loc[0];
                float y = cache[ci * 4 + 1] + loc[1];
                rects[i] = new android.graphics.RectF(
                        x, y, x + cache[ci * 4 + 2], y + cache[ci * 4 + 3]);
            }
        }
        info.getExtras().putParcelableArray(
                AccessibilityNodeInfo.EXTRA_DATA_TEXT_CHARACTER_LOCATION_KEY, rects);
    }

    // Action entry point for the provider. The accessibility-focus actions
    // are handled here — the framework only tracks accessibility focus for
    // real Views — and the focus change is reported to Go so Bellui can paint
    // its own in-scene focus ring (pre-rebrand tracker #759): TalkBack's green highlight cannot
    // render over the flat GPU surface. Everything else routes to the
    // per-node dispatch below.
    private static boolean a11yPerformAction(A11yHostView host, int virtualViewId,
            int action, Bundle args) {
        if (virtualViewId == AccessibilityNodeProvider.HOST_VIEW_ID) {
            return host.performAccessibilityAction(action, args);
        }
        A11yProxy p = mA11yProxies.get(virtualViewId);
        if (p == null) {
            return false;
        }
        switch (action) {
            case AccessibilityNodeInfo.ACTION_ACCESSIBILITY_FOCUS:
                if (virtualViewId == mA11yFocusedId) {
                    return false;
                }
                mA11yFocusedId = virtualViewId;
                a11ySendEvent(p, AccessibilityEvent.obtain(
                        AccessibilityEvent.TYPE_VIEW_ACCESSIBILITY_FOCUSED));
                goNativeActivity.accessibilityFocusChanged(virtualViewId, true);
                return true;
            case AccessibilityNodeInfo.ACTION_CLEAR_ACCESSIBILITY_FOCUS:
                if (virtualViewId != mA11yFocusedId) {
                    return false;
                }
                mA11yFocusedId = A11Y_NO_NODE;
                a11ySendEvent(p, AccessibilityEvent.obtain(
                        AccessibilityEvent.TYPE_VIEW_ACCESSIBILITY_FOCUS_CLEARED));
                goNativeActivity.accessibilityFocusChanged(virtualViewId, false);
                return true;
        }
        return a11yPerformNodeAction(p, action, args);
    }

    // Dispatches one node action — the former per-View delegate's
    // performAccessibilityAction. Dispatched by TalkBack only, never by real
    // touches, so handling these does not affect touch pass-through.
    private static boolean a11yPerformNodeAction(A11yProxy p, int action, Bundle args) {
        final int nodeId = p.nodeId, flags = p.flags;
        // Custom accessibility actions (pre-rebrand tracker #1025): map the Android
        // action id back to its Go registry id and dispatch it
        // through the standard action up-call as a custom kind.
        if (p.customIds != null && action >= A11Y_CUSTOM_ACTION_BASE) {
            for (int id : p.customIds) {
                if (action == A11Y_CUSTOM_ACTION_BASE + id) {
                    goNativeActivity.accessibilityAction(
                            nodeId, A11Y_ACTION_CUSTOM + id);
                    return true;
                }
            }
        }
        // Bring a (row, col) cell of a virtualized grid into view
        // (pre-rebrand tracker #817). Not a switch case: the action id is not a
        // compile-time constant.
        if (Build.VERSION.SDK_INT >= 23 && p.role == A11Y_ROLE_GRID
                && action == AccessibilityNodeInfo.AccessibilityAction
                        .ACTION_SCROLL_TO_POSITION.getId()) {
            int row = args != null
                    ? args.getInt(AccessibilityNodeInfo.ACTION_ARGUMENT_ROW_INT, -1) : -1;
            int col = args != null
                    ? args.getInt(AccessibilityNodeInfo.ACTION_ARGUMENT_COLUMN_INT, 0) : 0;
            if (row >= 0) {
                goNativeActivity.accessibilityActionScrollTo(nodeId, row, col);
                return true;
            }
            return false;
        }
        // Editable-text actions (pre-rebrand tracker #974 option D) are handled fully
        // here, against the published document (never a default View
        // traversal over the contentDescription). A false return
        // (document edge, empty selection, read-only) tells TalkBack
        // the action did not apply.
        if (a11yHasTextDoc(p)) {
            switch (action) {
                case AccessibilityNodeInfo.ACTION_SET_SELECTION:
                    return a11ySetSelection(p, args);
                case AccessibilityNodeInfo.ACTION_NEXT_AT_MOVEMENT_GRANULARITY:
                    return a11yTraverse(p, args, true);
                case AccessibilityNodeInfo.ACTION_PREVIOUS_AT_MOVEMENT_GRANULARITY:
                    return a11yTraverse(p, args, false);
                case AccessibilityNodeInfo.ACTION_SET_TEXT:
                    return a11ySetText(p, args);
                case AccessibilityNodeInfo.ACTION_COPY:
                    return a11yCopy(p, false);
                case AccessibilityNodeInfo.ACTION_CUT:
                    return a11yCopy(p, true);
                case AccessibilityNodeInfo.ACTION_PASTE:
                    return a11yPaste(p);
            }
        }
        switch (action) {
            case AccessibilityNodeInfo.ACTION_CLICK:
                if ((flags & A11Y_FLAG_PRESSABLE) != 0) {
                    goNativeActivity.accessibilityAction(nodeId, A11Y_ACTION_ACTIVATE);
                    return true;
                }
                break;
            case AccessibilityNodeInfo.ACTION_SCROLL_FORWARD:
                if ((flags & A11Y_FLAG_ADJUSTABLE) != 0) {
                    goNativeActivity.accessibilityAction(nodeId, A11Y_ACTION_INCREMENT);
                    return true;
                }
                if ((flags & A11Y_FLAG_SCROLLABLE) != 0) {
                    goNativeActivity.accessibilityAction(nodeId, A11Y_ACTION_SCROLL_FORWARD);
                    a11ySendScrolled(p);
                    return true;
                }
                break;
            case AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD:
                if ((flags & A11Y_FLAG_ADJUSTABLE) != 0) {
                    goNativeActivity.accessibilityAction(nodeId, A11Y_ACTION_DECREMENT);
                    return true;
                }
                if ((flags & A11Y_FLAG_SCROLLABLE) != 0) {
                    goNativeActivity.accessibilityAction(nodeId, A11Y_ACTION_SCROLL_BACKWARD);
                    a11ySendScrolled(p);
                    return true;
                }
                break;
            case AccessibilityNodeInfo.ACTION_LONG_CLICK:
                if ((flags & A11Y_FLAG_LONGPRESSABLE) != 0) {
                    goNativeActivity.accessibilityAction(nodeId, A11Y_ACTION_LONG_PRESS);
                    return true;
                }
                break;
            case AccessibilityNodeInfo.ACTION_DISMISS:
                if ((flags & A11Y_FLAG_DISMISSABLE) != 0) {
                    goNativeActivity.accessibilityAction(nodeId, A11Y_ACTION_DISMISS);
                    return true;
                }
                break;
        }
        // Unhandled action: tell TalkBack it did not apply (there
        // is no real View to fall back to).
        return false;
    }

    // Report a performed AT scroll: TalkBack listens for TYPE_VIEW_SCROLLED
    // from its scroll target to consider the action delivered and to move
    // focus onto newly revealed content. The widget scroll runs queued on
    // the Go main goroutine, so this is sent optimistically, like the
    // editable-text actions; the next commit publishes the moved tree.
    private static void a11ySendScrolled(A11yProxy p) {
        a11ySendEvent(p, AccessibilityEvent.obtain(AccessibilityEvent.TYPE_VIEW_SCROLLED));
    }

    private static AccessibilityNodeInfo a11yFindFocus(A11yHostView host, int focusType) {
        if (focusType == AccessibilityNodeInfo.FOCUS_ACCESSIBILITY
                && mA11yFocusedId != A11Y_NO_NODE) {
            return a11yCreateNodeInfo(host, mA11yFocusedId);
        }
        if (focusType == AccessibilityNodeInfo.FOCUS_INPUT) {
            // The node mirroring the canvas keyboard focus.
            for (A11yProxy p : mA11yProxies.values()) {
                if ((p.flags & A11Y_FLAG_FOCUSED) != 0) {
                    return a11yCreateNodeInfo(host, p.nodeId);
                }
            }
        }
        return null;
    }

    // a11yControlAt returns the topmost control among ids at a point, looking
    // into virtualized grids, or A11Y_NO_NODE when there is none. A control is
    // something a double-tap or a swipe up and down acts on: pressable,
    // adjustable, or a text field.
    private static int a11yControlAt(java.util.ArrayList<Integer> ids, float x, float y) {
        for (int i = ids.size() - 1; i >= 0; i--) {
            int id = ids.get(i).intValue();
            A11yProxy p = mA11yProxies.get(id);
            if (p == null) {
                continue;
            }
            if (p.role == A11Y_ROLE_GRID) {
                java.util.ArrayList<Integer> cells = mA11yChildOrder.get(id);
                if (cells != null && a11yContains(p, x, y)) {
                    int inGrid = a11yControlAt(cells, x, y);
                    if (inGrid != A11Y_NO_NODE) {
                        return inGrid;
                    }
                }
                continue;
            }
            boolean control = (p.flags & (A11Y_FLAG_PRESSABLE | A11Y_FLAG_ADJUSTABLE)) != 0
                || a11yIsTextField(p.role);
            if (control && a11yContains(p, x, y)) {
                return id;
            }
        }
        return A11Y_NO_NODE;
    }

    private static boolean a11yIsTextField(int role) {
        switch (role) {
            case A11Y_ROLE_TEXTFIELD:
            case A11Y_ROLE_TEXTAREA:
            case A11Y_ROLE_PASSWORD:
            case A11Y_ROLE_SEARCH:
                return true;
        }
        return false;
    }

    // The virtual node under a container-relative point, for touch
    // exploration. Later wire entries stack on top (overlays are appended
    // last), so the walk is back-to-front; a grid container only matches
    // where none of its cells do. The topmost control at the point wins over
    // what lies on it (#1957): an element that does nothing, such as the text
    // in a table cell, must not hide the cell a double-tap is for. iOS answers
    // the same way (belluiA11yControlAt). A button inside a field still wins,
    // as it follows the field.
    private static int a11yNodeAt(float x, float y) {
        java.util.ArrayList<Integer> roots = mA11yChildOrder.get(A11Y_NO_NODE);
        if (roots == null) {
            return A11Y_NO_NODE;
        }
        int control = a11yControlAt(roots, x, y);
        if (control != A11Y_NO_NODE) {
            return control;
        }
        int gridHit = A11Y_NO_NODE;
        for (int i = roots.size() - 1; i >= 0; i--) {
            int id = roots.get(i).intValue();
            A11yProxy p = mA11yProxies.get(id);
            if (p == null || !a11yContains(p, x, y)) {
                continue;
            }
            if (p.role != A11Y_ROLE_GRID) {
                return id;
            }
            java.util.ArrayList<Integer> cells = mA11yChildOrder.get(id);
            if (cells != null) {
                for (int j = cells.size() - 1; j >= 0; j--) {
                    int cid = cells.get(j).intValue();
                    A11yProxy cp = mA11yProxies.get(cid);
                    if (cp != null && a11yContains(cp, x, y)) {
                        return cid;
                    }
                }
            }
            if (gridHit == A11Y_NO_NODE) {
                gridHit = id;
            }
        }
        return gridHit;
    }

    private static boolean a11yContains(A11yProxy p, float x, float y) {
        return x >= p.x && x < p.x + p.w && y >= p.y && y < p.y + p.h;
    }

    // Sends the hover enter/exit pair for a change of the explored node —
    // TalkBack moves its accessibility focus on TYPE_VIEW_HOVER_ENTER.
    private static void a11ySetHovered(int nodeId) {
        if (nodeId == mA11yHoveredId) {
            return;
        }
        int prev = mA11yHoveredId;
        mA11yHoveredId = nodeId;
        if (nodeId != A11Y_NO_NODE) {
            a11ySendEventFor(nodeId, AccessibilityEvent.obtain(
                    AccessibilityEvent.TYPE_VIEW_HOVER_ENTER));
        }
        if (prev != A11Y_NO_NODE) {
            a11ySendEventFor(prev, AccessibilityEvent.obtain(
                    AccessibilityEvent.TYPE_VIEW_HOVER_EXIT));
        }
    }

    // The single full-screen, touch-transparent host of the virtual
    // accessibility tree. It never has child Views; its provider publishes
    // the semantic elements, and framework hover events (touch exploration)
    // are mapped onto them. Real (non-hover) touches never arrive here — the
    // GL surface consumes them through the native input queue.
    private static final class A11yHostView extends FrameLayout {
        private final AccessibilityNodeProvider mProvider = new AccessibilityNodeProvider() {
            @Override
            public AccessibilityNodeInfo createAccessibilityNodeInfo(int virtualViewId) {
                return a11yCreateNodeInfo(A11yHostView.this, virtualViewId);
            }

            @Override
            public AccessibilityNodeInfo findFocus(int focusType) {
                return a11yFindFocus(A11yHostView.this, focusType);
            }

            @Override
            public boolean performAction(int virtualViewId, int action, Bundle args) {
                return a11yPerformAction(A11yHostView.this, virtualViewId, action, args);
            }

            @Override
            public void addExtraDataToAccessibilityNodeInfo(int virtualViewId,
                    AccessibilityNodeInfo info, String extraDataKey, Bundle arguments) {
                a11yAddExtraData(virtualViewId, info, extraDataKey, arguments);
            }
        };

        A11yHostView(Context context) {
            super(context);
        }

        @Override
        public AccessibilityNodeProvider getAccessibilityNodeProvider() {
            return mProvider;
        }

        // Touch exploration: the framework turns the explore finger into
        // hover events; map them onto the virtual node under the pointer and
        // send the enter/exit pair TalkBack moves its focus from (the
        // ExploreByTouchHelper model — with no real child Views nothing else
        // would produce these events).
        @Override
        public boolean dispatchHoverEvent(MotionEvent event) {
            switch (event.getActionMasked()) {
                case MotionEvent.ACTION_HOVER_ENTER:
                case MotionEvent.ACTION_HOVER_MOVE:
                    a11ySetHovered(a11yNodeAt(event.getX(), event.getY()));
                    return true;
                case MotionEvent.ACTION_HOVER_EXIT:
                    a11ySetHovered(A11Y_NO_NODE);
                    return true;
            }
            return super.dispatchHoverEvent(event);
        }
    }

    // ---- Native web view hosting (webview package, #63) ----
    //
    // android.webkit.WebView hosted over the GL surface for
    // widget.NativeViewHost. The Java half necessarily lives here, in the dex
    // every app ships, because a WebView needs real Java subclasses
    // (WebViewClient, WebChromeClient, a message-channel callback) — none of
    // which can be created from JNI. The Go half stays an
    // optional import, so an app that embeds no web content links no Go code
    // for it; these methods simply go unused, and the native up-calls they
    // would make are never bound.
    //
    // Threading: every entry point below is called from a JNI thread and posts
    // to the UI thread with runOnUiThread, which preserves order — so a create
    // posted before a load runs before it, and no operation needs to block.
    // Queries that must answer synchronously (canGoBack, hasFocus) read a
    // shadow copy kept up to date on the UI thread instead of round-tripping,
    // which is what keeps them off the deadlock path (pre-rebrand tracker #973).

    private static final java.util.HashMap<Integer, BelluiWebViewHost> mWebViews =
            new java.util.HashMap<Integer, BelluiWebViewHost>();
    private static int mWebViewNextId = 1;

    // The #143 focus/IME trace. Off unless the operator turns it on at
    // runtime (`adb shell setprop log.tag.BelluiWebView DEBUG`), so the
    // instrumentation ships in every dex at no cost. Every line carries
    // uptimeMillis so host-side dumpsys snapshots can be correlated with
    // the in-process transitions.
    private static final String WEBVIEW_TRACE_TAG = "BelluiWebView";

    private static boolean webviewTraceOn() {
        return Log.isLoggable(WEBVIEW_TRACE_TAG, Log.DEBUG);
    }

    private static void webviewTrace(String msg) {
        if (webviewTraceOn()) {
            Log.d(WEBVIEW_TRACE_TAG, android.os.SystemClock.uptimeMillis() + " " + msg);
        }
    }

    // BelluiWebViewPanel is the clip FrameLayout with the hooks the plain
    // class cannot provide: the touch-driven focus arbitration, window-focus
    // transitions on the PANEL window (the other half of the two-window
    // arbitration — the activity's half logs from onWindowFocusChanged
    // above) and IME inset visibility as this window sees it.
    private static final class BelluiWebViewPanel extends FrameLayout {
        // The host this panel arbitrates for; set right after construction.
        BelluiWebViewHost host;

        // Down position of the in-flight gesture, for the tap-vs-scroll
        // decision on UP.
        private float mDownX, mDownY;

        BelluiWebViewPanel(Context context) {
            super(context);
        }

        // The promote-on-tap arbitration lives HERE and not in an
        // OnTouchListener: a ViewGroup's own touch listener only runs when
        // no child consumes the event, and the WebView child consumes every
        // tap — so a listener-based promote never fired for a tap in the
        // web area at all (#143's first instrumented run: taps inside the
        // panel produced no listener callback), which is why a cold tap
        // could not raise the keyboard. dispatchTouchEvent on the window's
        // root view sees every gesture before any child can claim it.
        @Override
        public boolean dispatchTouchEvent(android.view.MotionEvent ev) {
            if (host != null && host.inputOff) {
                return true; // swallowed: neither the page nor bellui gets it
            }
            if (host != null) {
                if (ev.getAction() == android.view.MotionEvent.ACTION_DOWN) {
                    // Promote as early as possible: window focus needs to
                    // be the panel's BEFORE an editor-focusing gesture, or
                    // Chromium treats the gesture as spent and refuses to
                    // raise the keyboard (external showSoftInput cannot
                    // override that policy).
                    host.lastTapX = ev.getX();
                    host.lastTapY = ev.getY();
                    mDownX = ev.getX();
                    mDownY = ev.getY();
                    webviewTrace("touch DOWN (" + ev.getX() + "," + ev.getY()
                            + ") panelWindowFocus=" + hasWindowFocus()
                            + " webViewFocus="
                            + (host.web != null && host.web.hasFocus()));
                    webviewPanelFocusable(host, true);
                }
                if (ev.getAction() == android.view.MotionEvent.ACTION_UP) {
                    webviewTrace("touch UP panelWindowFocus=" + hasWindowFocus());
                    // If the focus grant lost the race against this
                    // gesture, the editor is focused but the keyboard never
                    // came — replay the tap into the now-focused window,
                    // where it counts as the fresh gesture Chromium wants.
                    // No-op when the keyboard is already up. Only a TAP is
                    // replayed: a scroll or fling that moved past the touch
                    // slop must not become a synthetic click at its start
                    // point (a phantom link activation).
                    float dx = ev.getX() - mDownX;
                    float dy = ev.getY() - mDownY;
                    int slop = android.view.ViewConfiguration.get(getContext())
                            .getScaledTouchSlop();
                    if (dx * dx + dy * dy <= (float) slop * slop) {
                        final BelluiWebViewHost h = host;
                        postDelayed(new Runnable() {
                            @Override
                            public void run() { webviewReplayTapForIME(h); }
                        }, 250);
                        postDelayed(new Runnable() {
                            @Override
                            public void run() { webviewReplayTapForIME(h); }
                        }, 800);
                    } else {
                        webviewTrace("replay not scheduled: gesture moved past slop");
                    }
                }
            }
            return super.dispatchTouchEvent(ev);
        }

        // A mouse's hover and wheel, and TalkBack's explore by touch.
        @Override
        public boolean dispatchGenericMotionEvent(android.view.MotionEvent ev) {
            return (host != null && host.inputOff) || super.dispatchGenericMotionEvent(ev);
        }

        @Override
        protected boolean dispatchHoverEvent(android.view.MotionEvent ev) {
            return (host != null && host.inputOff) || super.dispatchHoverEvent(ev);
        }

        @Override
        public boolean dispatchKeyEvent(android.view.KeyEvent ev) {
            // The panel takes no window focus while the input is off, so a key
            // gets here only in the moment before the demotion lands. Back is
            // let through, as it is the app's.
            if (host != null && host.inputOff
                    && ev.getKeyCode() != android.view.KeyEvent.KEYCODE_BACK) {
                return true;
            }
            return super.dispatchKeyEvent(ev);
        }

        @Override
        public boolean dispatchDragEvent(android.view.DragEvent ev) {
            return (host == null || !host.inputOff) && super.dispatchDragEvent(ev);
        }

        @Override
        public void onWindowFocusChanged(boolean hasWindowFocus) {
            super.onWindowFocusChanged(hasWindowFocus);
            webviewTrace("panel windowFocus=" + hasWindowFocus);
        }

        @Override
        protected void onAttachedToWindow() {
            super.onAttachedToWindow();
            webviewTrace("panel attachedToWindow");
        }

        @Override
        protected void onDetachedFromWindow() {
            super.onDetachedFromWindow();
            webviewTrace("panel detachedFromWindow");
        }

        @Override
        public WindowInsets dispatchApplyWindowInsets(WindowInsets insets) {
            if (Build.VERSION.SDK_INT >= 30 && webviewTraceOn()) {
                webviewTrace("panel imeInsetVisible="
                        + insets.isVisible(WindowInsets.Type.ime()));
            }
            return super.dispatchApplyWindowInsets(insets);
        }
    }

    // Load states, matching webview.LoadState in navigation.go.
    private static final int WEBVIEW_LOAD_LOADING = 1;
    private static final int WEBVIEW_LOAD_COMPLETE = 2;
    private static final int WEBVIEW_LOAD_FAILED = 3;

    // Navigation kinds, matching webview.NavigationKind in navigation.go.
    private static final int WEBVIEW_NAV_OTHER = 0;
    private static final int WEBVIEW_NAV_LINK = 1;

    // Operations, matching webview.navOp in platform.go.
    private static final int WEBVIEW_OP_CAN_GO_BACK = 0;
    private static final int WEBVIEW_OP_GO_BACK = 1;
    private static final int WEBVIEW_OP_CAN_GO_FORWARD = 2;
    private static final int WEBVIEW_OP_GO_FORWARD = 3;
    private static final int WEBVIEW_OP_RELOAD = 4;
    private static final int WEBVIEW_OP_STOP_LOADING = 5;

    private static native void webviewMessage(long token, String origin, String body);

    private static native void webviewEvalDone(long token, long callID, String result, String err);

    private static native void webviewLoad(long token, int state, String url, String err);

    // webviewNavigate is answered synchronously because WebViewClient is: the
    // engine is blocked on the decision. The Go side hops to the main
    // goroutine and waits, so OnNavigate must return promptly — which is
    // already its documented contract.
    private static native boolean webviewNavigate(long token, String url, int kind,
            boolean mainFrame, boolean newWindow);

    // BelluiWebViewHost is the hole punch: a clipping FrameLayout carrying the
    // host's clip rectangle, with the WebView inside it carrying the host's own
    // rectangle. Without the clipping parent a web view inside a
    // container.Scroll would overflow the scroll's edge.
    private static final class BelluiWebViewHost {
        final long token;
        FrameLayout clip;
        WebView web;
        // The clip is hosted in its own panel WINDOW, not in the activity's
        // view hierarchy: a NativeActivity takes the window surface for GL,
        // so decor-view children are laid out and receive input but are never
        // drawn (#76 measured a WebView that answered taps and ran scripts
        // while completely invisible). A TYPE_APPLICATION_PANEL sub-window
        // has its own surface above the activity's; FLAG_NOT_TOUCH_MODAL
        // lets touches outside it fall through to bellui.
        android.view.WindowManager.LayoutParams lp;

        // Where the user last tapped, clip-local — replayed into the panel
        // once it holds window focus, because Chromium only raises the
        // keyboard for a fresh user gesture on an editor (see the touch
        // listener in doWebviewCreate).
        float lastTapX, lastTapY;

        // Shadow state, written on the UI thread and read from JNI threads, so
        // a synchronous query never has to block on the UI thread.
        volatile boolean canGoBack;
        volatile boolean canGoForward;
        volatile boolean hasFocus;

        // Focus requests posted to the UI thread that have not run yet; see
        // askFocus.
        private int focusAsks;

        // The watch over a load that has started and not finished, and whether
        // it reported the load in the engine's place (webviewWatchLoad). UI
        // thread.
        Runnable loadWatch;
        boolean loadWatched;

        // Keeps the user's input from the page (webviewSetInput). UI thread.
        boolean inputOff;

        // This side of the bridge's message channel for the page now shown,
        // an android.webkit.WebMessagePort. Typed Object so the class still
        // loads below API 23, where there is no channel (see
        // BelluiWebViewChannel). UI thread.
        Object port;

        BelluiWebViewHost(long token) {
            this.token = token;
        }

        // askFocus records a focus request that is about to be posted. hasFocus
        // answers with what was asked for until the request has run. The focus
        // bridge asks again on the next frame, which can come first, and the
        // old answer reads there as the page having just taken the focus: the
        // bridge then unfocused the Entry the focus was being given to
        // (#2280).
        synchronized void askFocus(boolean take) {
            focusAsks++;
            hasFocus = take;
        }

        // focusAskDone is called when a request has run, with the focus the
        // view then has.
        synchronized void focusAskDone(boolean focused) {
            focusAsks--;
            if (focusAsks == 0) {
                hasFocus = focused;
            }
        }

        // focusChanged is the view's own report. A request still waiting has
        // the last word.
        synchronized void focusChanged(boolean focused) {
            if (focusAsks == 0) {
                hasFocus = focused;
            }
        }

        void syncHistory() {
            if (web != null) {
                canGoBack = web.canGoBack();
                canGoForward = web.canGoForward();
            }
        }
    }

    static int webviewCreate(final long token, final String bridgeScript) {
        final int id;
        synchronized (mWebViews) {
            id = mWebViewNextId++;
        }
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return 0;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                activity.doWebviewCreate(id, token, bridgeScript);
            }
        });
        return id;
    }

    void doWebviewCreate(int id, long token, String bridgeScript) {
        final BelluiWebViewHost host = new BelluiWebViewHost(token);

        BelluiWebViewPanel panel = new BelluiWebViewPanel(this);
        panel.host = host;
        host.clip = panel;
        host.clip.setClipChildren(true);
        host.clip.setClipToPadding(true);
        host.clip.setVisibility(View.GONE); // shown once the host reports geometry

        if (webviewTraceOn()) {
            // Chromium's ImeAdapter state is reachable through chrome://inspect
            // only with WebView debugging on; ride the same runtime gate as the
            // trace so a production app never exposes it.
            WebView.setWebContentsDebuggingEnabled(true);
        }
        final WebView web = new WebView(this);
        host.web = web;
        web.getSettings().setJavaScriptEnabled(true);
        web.getSettings().setDomStorageEnabled(true);

        // The bridge is installed here or not at all: with no script the page
        // has neither window.bellui nor a channel to post to, which is the
        // guarantee behind webview.WebView.EnableBridge being opt-in. The Go
        // side sends no script when webviewChannelBridge says the device has
        // no message channels.
        //
        // There is deliberately no addJavascriptInterface: an object added
        // that way is reachable from every frame of every page, and it can't
        // tell who called it, so a page or any iframe in it could claim any
        // origin (GHSA-gc7q-cwxp-c96h). The page instead gets one end of a
        // message channel after each load (BelluiWebViewChannel), and what
        // arrives on it is attributed to the page it was handed to.
        final String shim = bridgeScript;

        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                int kind = request.isRedirect() ? WEBVIEW_NAV_OTHER : WEBVIEW_NAV_LINK;
                boolean allow = webviewNavigate(token, request.getUrl().toString(), kind,
                        request.isForMainFrame(), false);
                return !allow; // true means "handled by the app", i.e. cancelled
            }

            @Override
            public void onPageStarted(WebView view, String url, android.graphics.Bitmap favicon) {
                // Android offers no document-start user script, so the shim is
                // injected as early as a WebView allows. A page's own first
                // lines can therefore run before window.bellui exists — the
                // documented narrow race, also noted on the Go side.
                if (shim != null && shim.length() > 0) {
                    view.evaluateJavascript(shim, null);
                }
                webviewLoad(token, WEBVIEW_LOAD_LOADING, url, "");
                webviewWatchLoad(host, view, url, shim);
            }

            @Override
            public void onPageFinished(final WebView view, final String url) {
                if (host.loadWatched) {
                    // The watch reported this load already.
                    host.loadWatched = false;
                    webviewTrace("pageFinished after the watch, dropped: " + url);
                    return;
                }
                host.loadWatch = null;
                webviewPageFinished(host, view, url, shim);
            }

            @Override
            public void onReceivedError(WebView view, WebResourceRequest request,
                    WebResourceError error) {
                if (!request.isForMainFrame()) {
                    return; // sub-resource failures are not the view's load state
                }
                webviewLoad(token, WEBVIEW_LOAD_FAILED, request.getUrl().toString(),
                        String.valueOf(error.getDescription()));
            }
        });

        web.setOnFocusChangeListener(new View.OnFocusChangeListener() {
            @Override
            public void onFocusChange(View v, boolean focused) {
                host.focusChanged(focused);
            }
        });

        host.clip.addView(web, new FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.WRAP_CONTENT, FrameLayout.LayoutParams.WRAP_CONTENT));

        // Touching the web area is what asks for the keyboard: the panel
        // window starts NOT_FOCUSABLE so bellui keeps receiving keys, and a
        // touch inside flips it focusable before the WebView handles the
        // event — the overlay dance every view-over-NativeActivity does.
        // The hook is the panel's dispatchTouchEvent (see BelluiWebViewPanel),
        // NOT an OnTouchListener, which the consuming WebView child starves.

        // Hosted in a panel sub-window of the activity (own surface, drawn
        // above the GL frame) — see the comment on BelluiWebViewHost.lp for
        // why the decor view cannot host a visible view here.
        host.lp = new android.view.WindowManager.LayoutParams(
                0, 0,
                android.view.WindowManager.LayoutParams.TYPE_APPLICATION_PANEL,
                android.view.WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                        | android.view.WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL
                        | android.view.WindowManager.LayoutParams.FLAG_LAYOUT_NO_LIMITS,
                android.graphics.PixelFormat.TRANSLUCENT);
        host.lp.gravity = Gravity.TOP | Gravity.LEFT;
        // The panel must not dodge the IME on its own: when the keyboard
        // opens for the web view's editor, the window manager would pan the
        // whole panel up while bellui's per-frame geometry sync keeps putting
        // it back — a visible tug-of-war (#76: "something keeps repositioning
        // the webview"). bellui owns this window's position, exclusively;
        // keyboard avoidance is the layout's job like for any other widget.
        host.lp.softInputMode =
                android.view.WindowManager.LayoutParams.SOFT_INPUT_ADJUST_NOTHING;
        host.clip.setVisibility(View.GONE); // shown once real geometry arrives
        // NOT added here: the first attach can run before the activity's
        // window token exists (BadTokenException — the same startup race the
        // iOS backend had). webviewEnsureHosted adopts the panel as soon as
        // the token appears, retried from the per-frame focus poll.
        webviewEnsureHosted(host);

        synchronized (mWebViews) {
            mWebViews.put(Integer.valueOf(id), host);
        }
    }

    // webviewPageFinished reports a finished load and hands the page its end of
    // the bridge. UI thread only.
    static void webviewPageFinished(final BelluiWebViewHost host, final WebView view,
            final String url, String shim) {
        if (shim != null && shim.length() > 0) {
            // Idempotent; covers a missed start. The port is handed over once
            // the script has run, so the page's listener for it is in place: a
            // message posted before that is dropped.
            webviewTrace("pageFinished " + url + " getUrl=" + view.getUrl());
            view.evaluateJavascript(shim, new android.webkit.ValueCallback<String>() {
                @Override
                public void onReceiveValue(String ignored) {
                    BelluiWebViewChannel.handOver(host, view, url);
                }
            });
        }
        host.syncHistory();
        webviewLoad(host.token, WEBVIEW_LOAD_COMPLETE, url, "");
    }

    // How often a started load is looked at, and how many looks in a row must
    // find it done before the watch reports it.
    private static final int WEBVIEW_WATCH_MS = 100;
    private static final int WEBVIEW_WATCH_LOOKS = 2;

    // Not the panel's own postDelayed: a panel not hosted yet holds those back.
    private static final android.os.Handler webviewMain =
            new android.os.Handler(android.os.Looper.getMainLooper());

    // webviewWatchLoad reports a load as finished when the engine never does.
    // The engine loses onPageFinished when loadDataWithBaseURL follows an
    // about:blank or another literal page within some 60 ms, although the new
    // page loads and runs (#2279, measured on WebView 159). Without the
    // report the page also never gets its end of the bridge. So while a load
    // has started and not finished, its progress is looked at: at 100 the
    // engine is done, and if it has said nothing by the next look, it won't.
    // UI thread only.
    static void webviewWatchLoad(final BelluiWebViewHost host, final WebView view,
            final String url, final String shim) {
        host.loadWatched = false;
        host.loadWatch = new Runnable() {
            private int done;

            @Override
            public void run() {
                if (host.web != view || host.loadWatch != this) {
                    return; // destroyed, finished or replaced
                }
                done = view.getProgress() == 100 ? done + 1 : 0;
                if (done < WEBVIEW_WATCH_LOOKS) {
                    webviewMain.postDelayed(this, WEBVIEW_WATCH_MS);
                    return;
                }
                webviewTrace("watch: the engine never reported " + url);
                host.loadWatch = null;
                host.loadWatched = true;
                webviewPageFinished(host, view, url, shim);
            }
        };
        webviewMain.postDelayed(host.loadWatch, WEBVIEW_WATCH_MS);
    }

    // webviewEnsureHosted adds the panel window once the activity's window
    // token exists. UI thread only; safe to call repeatedly.
    static void webviewEnsureHosted(BelluiWebViewHost host) {
        GoNativeActivity activity = goNativeActivity;
        if (activity == null || host == null || host.clip == null || host.lp == null
                || host.clip.getParent() != null) {
            return;
        }
        android.os.IBinder token = activity.getWindow().getDecorView().getWindowToken();
        if (token == null) {
            return; // window not up yet; the focus poll retries
        }
        host.lp.token = token;
        // Named so the panel is identifiable in `dumpsys window`/`dumpsys
        // input_method` output — the host-side half of the #143 trace.
        host.lp.setTitle("BelluiWebViewPanel");
        activity.getWindowManager().addView(host.clip, host.lp);
        webviewTrace("panel added to window manager");
        // Added — and kept — NOT_FOCUSABLE until a tap in the web area asks
        // for promotion: an attached sub-window that is focusable HOLDS the
        // app's window focus outright on this platform (taps on the activity
        // never demote it — #76 measured bellui's keyboard starving the
        // moment the panel was left focusable while idle). The flags are the
        // arbiter, so they are driven by the two explicit signals: a web-area
        // tap promotes, the focus bridge's resign demotes.
    }

    // webviewReplayTapForIME re-delivers the user's last tap to the web view
    // after the panel window gained focus, if the keyboard has not appeared.
    // Chromium raises the IME only for a fresh user gesture on an editor;
    // when the original gesture raced the window-focus grant it is spent, so
    // an equivalent gesture is synthesized at the same spot — inside a
    // focused window this time. UI thread only.
    static void webviewReplayTapForIME(BelluiWebViewHost host) {
        if (host != null && host.inputOff) {
            webviewTrace("replayTap skipped: input is off");
            return;
        }
        if (host == null || host.clip == null || host.web == null
                || host.clip.getParent() == null) {
            webviewTrace("replayTap skipped: panel gone");
            return;
        }
        if (!host.clip.hasWindowFocus()) {
            webviewTrace("replayTap skipped: panel never got window focus");
            return;
        }
        if (android.os.Build.VERSION.SDK_INT >= 30) {
            android.view.WindowInsets insets = host.clip.getRootWindowInsets();
            if (insets != null && insets.isVisible(android.view.WindowInsets.Type.ime())) {
                webviewTrace("replayTap skipped: IME already visible");
                return; // the keyboard made it after all
            }
        }
        // Chromium hands the IMM an InputConnection only while an editable
        // element is focused; without one, the tap hit a link or plain
        // content and re-dispatching it would be a phantom second click.
        GoNativeActivity activity = goNativeActivity;
        if (activity != null) {
            android.view.inputmethod.InputMethodManager imm =
                    (android.view.inputmethod.InputMethodManager)
                            activity.getSystemService(INPUT_METHOD_SERVICE);
            if (imm != null && !imm.isActive(host.web)) {
                webviewTrace("replayTap skipped: no active input connection (not an editor tap)");
                return;
            }
        }
        webviewTrace("replayTap firing at (" + host.lastTapX + "," + host.lastTapY
                + ") webViewFocus=" + host.web.hasFocus());
        long now = android.os.SystemClock.uptimeMillis();
        float x = host.lastTapX - host.web.getLeft();
        float y = host.lastTapY - host.web.getTop();
        android.view.MotionEvent down = android.view.MotionEvent.obtain(
                now, now, android.view.MotionEvent.ACTION_DOWN, x, y, 0);
        android.view.MotionEvent up = android.view.MotionEvent.obtain(
                now, now + 30, android.view.MotionEvent.ACTION_UP, x, y, 0);
        host.web.dispatchTouchEvent(down);
        host.web.dispatchTouchEvent(up);
        down.recycle();
        up.recycle();
    }

    // webviewNudgeIME asks the IME to show for the web view's focused editor,
    // used after the panel window turned focusable — the editor's own request
    // raced the flag and was dropped. A view with no editable focus makes
    // this a no-op.
    static void webviewNudgeIME(BelluiWebViewHost host) {
        GoNativeActivity activity = goNativeActivity;
        if (activity == null || host == null || host.web == null) {
            return;
        }
        // The re-add detached and re-attached the view, which clears its VIEW
        // focus (the page's DOM editor focus survives in the renderer);
        // re-assert it so Chromium's ImeAdapter has focused-view + focused-
        // window and hoists the keyboard for the focused editor.
        if (!host.web.hasFocus()) {
            host.web.setFocusableInTouchMode(true);
            host.web.requestFocus();
        }
        if (!host.web.hasFocus()) {
            webviewTrace("nudgeIME skipped: web view refused view focus");
            return;
        }
        android.view.inputmethod.InputMethodManager imm =
                (android.view.inputmethod.InputMethodManager)
                        activity.getSystemService(INPUT_METHOD_SERVICE);
        if (imm != null) {
            boolean accepted = imm.showSoftInput(host.web, 0);
            webviewTrace("nudgeIME showSoftInput accepted=" + accepted
                    + " panelWindowFocus=" + host.clip.hasWindowFocus());
        }
    }

    // webviewAnyPanelFocused reports whether any webview panel window is
    // currently focusable — i.e. holds (or is about to hold) the keyboard.
    static boolean webviewAnyPanelFocused() {
        synchronized (mWebViews) {
            for (BelluiWebViewHost h : mWebViews.values()) {
                // Window focus, not the focusable flag: the panel is normally
                // focusable while idle, and gating the driver's hide on the
                // flag would stop bellui's own entries hiding their keyboard.
                if (h.clip != null && h.clip.hasWindowFocus()) {
                    return true;
                }
            }
        }
        return false;
    }

    // webviewPanelFocusable is the whole focus arbiter: an attached
    // sub-window that is focusable holds the app's window focus outright
    // (taps on the activity never demote it), so promoting the panel gives
    // the web editor the keyboard and demoting it gives the keyboard back to
    // bellui. Driven by exactly two signals — a web-area tap promotes, the
    // focus bridge's resign demotes. UI thread only.
    static void webviewPanelFocusable(BelluiWebViewHost host, boolean focusable) {
        GoNativeActivity activity = goNativeActivity;
        if (activity == null || host == null || host.lp == null || host.clip == null
                || host.clip.getParent() == null) {
            return;
        }
        if (focusable && host.inputOff) {
            webviewTrace("panelFocusable refused: input is off");
            return;
        }
        boolean isFocusable =
                (host.lp.flags & android.view.WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE) == 0;
        if (focusable == isFocusable) {
            webviewTrace("panelFocusable no-op: already " + focusable);
            return;
        }
        webviewTrace((focusable ? "promote" : "demote")
                + " panel: windowFocus=" + host.clip.hasWindowFocus()
                + " activityWindowFocus="
                + activity.getWindow().getDecorView().hasWindowFocus());
        if (focusable) {
            host.lp.flags &= ~android.view.WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE;
            activity.getWindowManager().updateViewLayout(host.clip, host.lp);
        } else {
            host.lp.flags |= android.view.WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE;
            activity.getWindowManager().updateViewLayout(host.clip, host.lp);
            // No sneaky re-promotion afterwards: a focusable panel holds the
            // app's window focus outright, so restoring it here would starve
            // bellui's own keyboard again. The next web-area tap promotes.
        }
    }

    private static BelluiWebViewHost webviewHost(int id) {
        synchronized (mWebViews) {
            return mWebViews.get(Integer.valueOf(id));
        }
    }

    // webviewChannelBridge reports whether the bridge can run here: it needs
    // WebView message channels, which arrived in API 23. The Go side asks
    // before it hands over a bridge script, and an embedded dex that predates
    // this method answers nothing, which Go reads as no. Either way the view
    // gets no bridge rather than an unsafe one.
    static boolean webviewChannelBridge() {
        return Build.VERSION.SDK_INT >= 23;
    }

    // BelluiWebViewChannel is the transport of the JS bridge. After each page
    // load the page's main frame is handed one end of a fresh message channel,
    // targeted at the origin of the page that loaded, so the browser delivers
    // it only to that page and never to an iframe in it. Everything that
    // arrives on the other end is reported with that page's URL, from which the
    // Go side takes the origin. Nothing the page says can change it.
    //
    // A page whose URL has no origin to target (data:, about:blank, LoadHTML
    // with no base URL) is handed the port with "*", and only if the view is
    // still on that URL. Such a page reports as OriginOpaque.
    //
    // A class of its own because the channel classes arrived in API 23: only
    // webviewChannelBridge's yes leads here.
    @android.annotation.TargetApi(23)
    private static final class BelluiWebViewChannel {
        static void handOver(BelluiWebViewHost host, WebView view, final String url) {
            if (host.web != view || url == null) {
                webviewTrace("bridge port: not handed, view gone or no url");
                return; // destroyed meanwhile
            }
            android.net.Uri target = targetOrigin(url);
            // An http or https target is enforced by the engine: the port is
            // delivered only if the main frame still has that origin. "*" is
            // not, so the view must still be on the page that finished. (Not
            // checked for the others: after loadDataWithBaseURL, getUrl()
            // says about:blank while the page has the base URL's origin.)
            // After a load the engine never reported (webviewWatchLoad),
            // getUrl() gives LoadHTML's page its internal data: URL. Between
            // two pages that both report as OriginOpaque the port tells no lie.
            if (target.toString().equals("*")) {
                String now = view.getUrl();
                if (now == null || !(now.equals(url) || (isOpaque(now) && isOpaque(url)))) {
                    webviewTrace("bridge port: not handed, finished " + url + " but now at " + now);
                    return; // it has moved on; the next page gets its own
                }
            }
            close(host);

            android.webkit.WebMessagePort[] ports = view.createWebMessageChannel();
            final long token = host.token;
            ports[0].setWebMessageCallback(new android.webkit.WebMessagePort.WebMessageCallback() {
                @Override
                public void onMessage(android.webkit.WebMessagePort port,
                        android.webkit.WebMessage message) {
                    String body = message.getData();
                    if (body != null) {
                        webviewMessage(token, url, body);
                    }
                }
            });
            host.port = ports[0];
            webviewTrace("bridge port -> " + target + " for " + url);
            view.postWebMessage(
                    new android.webkit.WebMessage("bellui-port",
                            new android.webkit.WebMessagePort[] {ports[1]}),
                    target);
        }

        static void close(BelluiWebViewHost host) {
            if (host.port != null) {
                ((android.webkit.WebMessagePort) host.port).close();
                host.port = null;
            }
        }

        // isOpaque reports a URL only the app can load at the top, whose page
        // the Go side calls OriginOpaque.
        private static boolean isOpaque(String url) {
            return url.equals("about:blank") || url.startsWith("data:");
        }

        // targetOrigin is the origin postWebMessage may deliver to: the page's
        // own for http and https, and "*" otherwise, since an opaque origin
        // can't be named.
        static android.net.Uri targetOrigin(String url) {
            android.net.Uri u = android.net.Uri.parse(url);
            String scheme = u.getScheme();
            String host = u.getHost();
            if (scheme == null || host == null || host.length() == 0) {
                return android.net.Uri.parse("*");
            }
            scheme = scheme.toLowerCase(java.util.Locale.ROOT);
            if (!scheme.equals("http") && !scheme.equals("https")) {
                return android.net.Uri.parse("*");
            }
            String origin = scheme + "://" + host;
            if (u.getPort() != -1) {
                origin += ":" + u.getPort();
            }
            return android.net.Uri.parse(origin);
        }
    }

    static void webviewDestroy(final int id) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                BelluiWebViewHost host;
                synchronized (mWebViews) {
                    host = mWebViews.remove(Integer.valueOf(id));
                }
                if (host == null) {
                    return; // already destroyed
                }
                if (host.port != null) {
                    BelluiWebViewChannel.close(host);
                }
                if (host.web != null) {
                    // Stop the engine and clear its clients before tearing the
                    // view down, so nothing already in flight reports through a
                    // token the Go side has just dropped.
                    host.web.setWebViewClient(new WebViewClient());
                    host.web.stopLoading();
                    host.web.loadUrl("about:blank");
                    host.clip.removeView(host.web);
                    host.web.destroy();
                    host.web = null;
                }
                if (host.clip.getParent() != null) {
                    activity.getWindowManager().removeView(host.clip);
                }
                host.clip = null;
                host.lp = null;
            }
        });
    }

    static void webviewSetGeometry(final int id,
            final int clipX, final int clipY, final int clipW, final int clipH,
            final int viewX, final int viewY, final int viewW, final int viewH) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                BelluiWebViewHost host = webviewHost(id);
                if (host == null || host.clip == null || host.lp == null) {
                    return;
                }
                webviewEnsureHosted(host);
                // The clip IS the panel window, so its rectangle is window
                // geometry rather than layout margins.
                host.lp.x = clipX;
                host.lp.y = clipY;
                host.lp.width = clipW;
                host.lp.height = clipH;
                if (host.clip.getParent() != null) {
                    activity.getWindowManager().updateViewLayout(host.clip, host.lp);
                }

                if (host.web != null) {
                    FrameLayout.LayoutParams webParams =
                            (FrameLayout.LayoutParams) host.web.getLayoutParams();
                    webParams.width = viewW;
                    webParams.height = viewH;
                    // Placed relative to the clip, so whatever falls outside it
                    // is masked by the parent rather than drawn.
                    webParams.leftMargin = viewX - clipX;
                    webParams.topMargin = viewY - clipY;
                    webParams.gravity = Gravity.TOP | Gravity.LEFT;
                    host.web.setLayoutParams(webParams);
                }
            }
        });
    }

    static void webviewSetVisible(final int id, final boolean visible) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                BelluiWebViewHost host = webviewHost(id);
                if (host != null && host.clip != null) {
                    host.clip.setVisibility(visible ? View.VISIBLE : View.GONE);
                }
            }
        });
    }

    // webviewSetInput lets the user's input reach the page, or keeps it from it
    // while the page goes on running. The panel swallows touches, hover and
    // the wheel (BelluiWebViewPanel), and takes no window focus, which is
    // where keys and the IME go. TalkBack clicks a page's elements past the
    // touch path, so the page leaves its tree as well.
    static void webviewSetInput(final int id, final boolean on) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                BelluiWebViewHost host = webviewHost(id);
                if (host == null || host.clip == null || host.web == null
                        || host.inputOff == !on) {
                    return;
                }
                webviewTrace("setInput on=" + on);
                // Without this the panel gives the web view its view focus back
                // after clearFocus, and the page reads as holding the keyboard.
                host.clip.setDescendantFocusability(on
                        ? android.view.ViewGroup.FOCUS_BEFORE_DESCENDANTS
                        : android.view.ViewGroup.FOCUS_BLOCK_DESCENDANTS);
                if (!on) {
                    // End a gesture under way, so the page isn't left pressed.
                    long now = android.os.SystemClock.uptimeMillis();
                    android.view.MotionEvent cancel = android.view.MotionEvent.obtain(
                            now, now, android.view.MotionEvent.ACTION_CANCEL, 0, 0, 0);
                    host.web.dispatchTouchEvent(cancel);
                    cancel.recycle();
                    host.web.clearFocus();
                    webviewPanelFocusable(host, false);
                }
                host.inputOff = !on;
                host.clip.setImportantForAccessibility(on
                        ? View.IMPORTANT_FOR_ACCESSIBILITY_AUTO
                        : View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS);
            }
        });
    }

    static void webviewLoadURL(final int id, final String url) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                BelluiWebViewHost host = webviewHost(id);
                if (host != null && host.web != null) {
                    host.web.loadUrl(url);
                }
            }
        });
    }

    static void webviewLoadHTML(final int id, final String html, final String baseURL) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                BelluiWebViewHost host = webviewHost(id);
                if (host != null && host.web != null) {
                    host.web.loadDataWithBaseURL(
                            baseURL == null || baseURL.length() == 0 ? null : baseURL,
                            html, "text/html", "UTF-8", null);
                }
            }
        });
    }

    static void webviewEval(final int id, final String js, final long callID,
            final boolean wantResult) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                final BelluiWebViewHost host = webviewHost(id);
                if (host == null || host.web == null) {
                    if (wantResult) {
                        webviewEvalDone(0, callID, "", "webview: not attached to a window");
                    }
                    return;
                }
                if (!wantResult) {
                    host.web.evaluateJavascript(js, null);
                    return;
                }
                host.web.evaluateJavascript(js, new android.webkit.ValueCallback<String>() {
                    @Override
                    public void onReceiveValue(String value) {
                        // evaluateJavascript already hands back a JSON encoding
                        // of the value, which is exactly the eval contract; it
                        // has no channel for a thrown exception, so a script
                        // that throws reports null rather than an error.
                        webviewEvalDone(host.token, callID,
                                value == null ? "null" : value, "");
                    }
                });
            }
        });
    }

    // webviewNav answers the queries from shadow state and posts the commands,
    // so nothing here blocks a JNI thread on the UI thread.
    static boolean webviewNav(final int id, final int op) {
        final BelluiWebViewHost host = webviewHost(id);
        if (host == null) {
            return false;
        }
        switch (op) {
        case WEBVIEW_OP_CAN_GO_BACK:
            return host.canGoBack;
        case WEBVIEW_OP_CAN_GO_FORWARD:
            return host.canGoForward;
        case WEBVIEW_OP_GO_BACK:
            if (!host.canGoBack) {
                return false;
            }
            break;
        case WEBVIEW_OP_GO_FORWARD:
            if (!host.canGoForward) {
                return false;
            }
            break;
        default:
            break;
        }

        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return false;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                BelluiWebViewHost h = webviewHost(id);
                if (h == null || h.web == null) {
                    return;
                }
                switch (op) {
                case WEBVIEW_OP_GO_BACK:
                    h.web.goBack();
                    break;
                case WEBVIEW_OP_GO_FORWARD:
                    h.web.goForward();
                    break;
                case WEBVIEW_OP_RELOAD:
                    h.web.reload();
                    break;
                case WEBVIEW_OP_STOP_LOADING:
                    h.web.stopLoading();
                    break;
                }
                h.syncHistory();
            }
        });
        return true;
    }

    static boolean webviewHasFocus(final int id) {
        BelluiWebViewHost host = webviewHost(id);
        if (host == null) {
            return false;
        }
        if (host.clip != null && host.clip.getParent() == null) {
            // Polled every frame by the host's focus bridge, which makes this
            // the heartbeat that retries hosting until the window token
            // exists (see webviewEnsureHosted).
            final GoNativeActivity activity = goNativeActivity;
            if (activity != null) {
                activity.runOnUiThread(new Runnable() {
                    @Override
                    public void run() {
                        webviewEnsureHosted(webviewHost(id));
                    }
                });
            }
        }
        return host.hasFocus;
    }

    static boolean webviewSetFocus(final int id, final boolean take) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            return false;
        }
        final BelluiWebViewHost host = webviewHost(id);
        if (host == null) {
            return false;
        }
        if (!take && !host.hasFocus) {
            return true; // nothing of ours to give back
        }
        host.askFocus(take);
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                if (host.web == null) {
                    host.focusAskDone(false);
                    return; // destroyed meanwhile
                }
                // The panel window's focusability decides where keys and the
                // IME go; the view focus follows inside it.
                webviewTrace("setFocus take=" + take + " (focus bridge)");
                webviewPanelFocusable(host, take);
                if (take) {
                    host.web.setFocusableInTouchMode(true);
                    host.web.requestFocus();
                } else {
                    host.web.clearFocus();
                    // Nothing is focused in its place: bellui's own keyboard
                    // input goes through the shadow EditText, which claims
                    // focus only while an entry is focused.
                }
                host.focusAskDone(host.web.hasFocus());
            }
        });
        return true;
    }

    // Sign in with Apple's web page, for the auth package (#1776). Apple's
    // authorize page opens in a Custom Tab, as Apple documents for platforms
    // without its SDK. Apple sends the tab to the app's HTTPS return page,
    // which forwards the answer to a URL the app registers; Chrome then starts
    // this activity with that URL, which handleIntent passes here first. The
    // pending request's state, a random string Apple echoes back, tells its
    // answer from any other link. A plain Custom Tab says nothing when the
    // user closes it, so the activity resuming after the tab took over, with
    // no answer, is the cancel.
    //
    // Chrome starts the return with NEW_TASK|CLEAR_TOP. The manifest makes
    // this activity singleTop, so the running instance takes the answer in
    // onNewIntent, before onResume could read the tab's close as a cancel
    // (#1786). The pending request is static all the same: an app built
    // with an older manifest gets a new instance, which takes it in onCreate.
    private static final Object authWebLock = new Object();
    private static long authWebToken; // 0: nothing pending
    private static String authWebState;
    private static boolean authWebLeft; // paused since the tab was opened

    private static native void authWebDone(long token, int status, String url, String err);

    static void authWebSignIn(final long token, final String url, final String state) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            authWebDone(token, AUTH_FAILED, "", "no activity to open the sign-in page from");
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                activity.doAuthWebSignIn(token, url, state);
            }
        });
    }

    void doAuthWebSignIn(long token, String url, String state) {
        long superseded;
        synchronized (authWebLock) {
            superseded = authWebToken;
            authWebToken = token;
            authWebState = state;
            authWebLeft = false;
        }
        if (superseded != 0) {
            authWebDone(superseded, AUTH_CANCELLED, "", "");
        }
        // A Custom Tab: ACTION_VIEW with the EXTRA_SESSION key, as
        // androidx.browser builds it. A browser without Custom Tabs ignores the
        // extra and opens the page itself, and the return works the same.
        Intent intent = new Intent(Intent.ACTION_VIEW, Uri.parse(url));
        Bundle session = new Bundle();
        session.putBinder("android.support.customtabs.extra.SESSION", null);
        intent.putExtras(session);
        try {
            startActivity(intent);
        } catch (Throwable e) {
            if (authWebClear(token)) {
                authWebDone(token, AUTH_FAILED, "", "no browser to open the sign-in page: " + e);
            }
        }
    }

    // authWebCancel forgets a request the auth package stopped waiting for,
    // in a Custom Tab or an Auth Tab.
    static void authWebCancel(long token) {
        authWebClear(token);
        authTabClear(token);
    }

    // Chrome's Auth Tab, for a sign-in whose redirect is an https URL (#1792).
    // The browser catches the provider's redirect to https://host/path,
    // checks with Digital Asset Links that the domain's assetlinks.json names
    // this app and its signing key, and hands the URL back as this activity's
    // result. The intent is built by hand, with the extras androidx.browser
    // 1.9 sets, since the app ships no androidx; the result comes through
    // onActivityResult, which a NativeActivity has (measured on Chrome 158,
    // #1776). A browser without the Auth Tab would open a plain Custom Tab
    // that never returns the redirect, so it is refused up front.
    private static final String AUTH_TAB_CATEGORY = "androidx.browser.auth.category.AuthTab";
    private static final int AUTH_TAB_VERIFICATION_FAILED = 2;
    private static final int AUTH_TAB_VERIFICATION_TIMED_OUT = 3;
    private static long authTabToken; // 0: nothing pending; under authWebLock

    static void authTabSignIn(final long token, final String url, final String host, final String path) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            authWebDone(token, AUTH_FAILED, "", "no activity to open the sign-in page from");
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                activity.doAuthTabSignIn(token, url, host, path);
            }
        });
    }

    void doAuthTabSignIn(long token, String url, String host, String path) {
        String browser = authTabBrowser();
        if (browser == null) {
            authWebDone(token, AUTH_FAILED, "",
                    "the default browser has no Auth Tab, which a sign-in with an https redirect needs "
                    + "(Chrome 137 and later have one)");
            return;
        }
        long superseded;
        synchronized (authWebLock) {
            superseded = authTabToken;
            authTabToken = token;
        }
        if (superseded != 0) {
            authWebDone(superseded, AUTH_CANCELLED, "", "");
        }
        Intent intent = new Intent(Intent.ACTION_VIEW, Uri.parse(url));
        intent.setPackage(browser);
        Bundle session = new Bundle();
        session.putBinder("android.support.customtabs.extra.SESSION", null);
        intent.putExtras(session);
        intent.putExtra("androidx.browser.auth.extra.LAUNCH_AUTH_TAB", true);
        intent.putExtra("androidx.browser.auth.extra.HTTPS_REDIRECT_HOST", host);
        intent.putExtra("androidx.browser.auth.extra.HTTPS_REDIRECT_PATH", path);
        try {
            startActivityForResult(intent, AUTH_TAB_CODE);
        } catch (Throwable e) {
            if (authTabClear(token)) {
                authWebDone(token, AUTH_FAILED, "", "could not open the Auth Tab: " + e);
            }
        }
    }

    // authTabBrowser is the default browser's package when that browser has
    // an Auth Tab, which its Custom Tabs service declares with a category.
    // Finding both needs the manifest's <queries> on API 30 and later.
    private String authTabBrowser() {
        PackageManager pm = getPackageManager();
        Intent view = new Intent(Intent.ACTION_VIEW, Uri.parse("https://"));
        view.addCategory(Intent.CATEGORY_BROWSABLE);
        ResolveInfo def = pm.resolveActivity(view, PackageManager.MATCH_DEFAULT_ONLY);
        if (def == null || def.activityInfo == null) {
            return null;
        }
        String pkg = def.activityInfo.packageName;
        Intent service = new Intent("android.support.customtabs.action.CustomTabsService");
        service.setPackage(pkg);
        java.util.List<ResolveInfo> services = pm.queryIntentServices(service, PackageManager.GET_RESOLVED_FILTER);
        if (services == null) {
            return null;
        }
        for (ResolveInfo s : services) {
            if (s.filter != null && s.filter.hasCategory(AUTH_TAB_CATEGORY)) {
                return pkg;
            }
        }
        return null;
    }

    private static boolean authTabClear(long token) {
        synchronized (authWebLock) {
            if (authTabToken != token || token == 0) {
                return false;
            }
            authTabToken = 0;
            return true;
        }
    }

    private void authTabReturned(int resultCode, Intent data) {
        long token;
        synchronized (authWebLock) {
            token = authTabToken;
            authTabToken = 0;
        }
        if (token == 0) {
            return;
        }
        Uri uri = data != null ? data.getData() : null;
        if (resultCode == Activity.RESULT_OK && uri != null) {
            authWebDone(token, AUTH_OK, uri.toString(), "");
        } else if (resultCode == Activity.RESULT_CANCELED) {
            authWebDone(token, AUTH_CANCELLED, "", "");
        } else if (resultCode == AUTH_TAB_VERIFICATION_FAILED) {
            authWebDone(token, AUTH_FAILED, "",
                    "the browser could not verify the redirect's domain for this app: its "
                    + "/.well-known/assetlinks.json must name this app and its signing key");
        } else if (resultCode == AUTH_TAB_VERIFICATION_TIMED_OUT) {
            authWebDone(token, AUTH_FAILED, "", "the browser timed out verifying the redirect's domain");
        } else {
            authWebDone(token, AUTH_FAILED, "", "the Auth Tab returned result " + resultCode);
        }
    }

    // authWebClear forgets the pending request if it is token's, and reports
    // whether it was.
    private static boolean authWebClear(long token) {
        synchronized (authWebLock) {
            if (authWebToken != token || token == 0) {
                return false;
            }
            authWebToken = 0;
            authWebState = null;
            return true;
        }
    }

    // authWebTakeReturn hands data to the pending request when it carries the
    // request's state, in its fragment (as Apple sends it) or its query.
    private static boolean authWebTakeReturn(Uri data) {
        long token;
        synchronized (authWebLock) {
            if (authWebToken == 0 || !authWebState.equals(authWebStateOf(data))) {
                return false;
            }
            token = authWebToken;
            authWebToken = 0;
            authWebState = null;
        }
        authWebDone(token, AUTH_OK, data.toString(), "");
        return true;
    }

    private static String authWebStateOf(Uri data) {
        String fragment = data.getEncodedFragment();
        if (fragment != null) {
            String s = Uri.parse("x://x/?" + fragment).getQueryParameter("state");
            if (s != null) {
                return s;
            }
        }
        return data.isHierarchical() ? data.getQueryParameter("state") : null;
    }

    private static void authWebNotePause() {
        synchronized (authWebLock) {
            if (authWebToken != 0) {
                authWebLeft = true;
            }
        }
    }

    private static void authWebNoteResume() {
        long token;
        synchronized (authWebLock) {
            if (authWebToken == 0 || !authWebLeft) {
                return;
            }
            token = authWebToken;
            authWebToken = 0;
            authWebState = null;
        }
        authWebDone(token, AUTH_CANCELLED, "", "");
    }

    // Sign in with Google through Credential Manager, for the auth package
    // (#1042). Credential Manager is androidx code that only an app signing in
    // ships, in its android/libs, so it is reached by reflection: an app
    // without the libraries carries none of it, and asking for it reports
    // which libraries are missing. The callback interface is implemented with
    // java.lang.reflect.Proxy for the same reason.
    //
    // Statuses, matching auth/signin_android.go.
    private static final int AUTH_OK = 0;
    private static final int AUTH_CANCELLED = 1;
    private static final int AUTH_FAILED = 2;
    private static final int AUTH_MISSING_LIBRARIES = 3;

    private static final String AUTH_GOOGLE_ID_TOKEN_TYPE =
            "com.google.android.libraries.identity.googleid.TYPE_GOOGLE_ID_TOKEN_CREDENTIAL";
    private static final String AUTH_GOOGLE_SIWG_TOKEN_TYPE =
            "com.google.android.libraries.identity.googleid.TYPE_GOOGLE_ID_TOKEN_SIWG_CREDENTIAL";

    private static native void authGoogleDone(long token, int status, String idToken,
            String email, String name, String err);

    static void authGoogleSignIn(final long token, final String serverClientId, final String nonce) {
        final GoNativeActivity activity = goNativeActivity;
        if (activity == null) {
            authGoogleDone(token, AUTH_FAILED, "", "", "", "no activity to show the sign-in sheet");
            return;
        }
        activity.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                activity.doAuthGoogleSignIn(token, serverClientId, nonce);
            }
        });
    }

    void doAuthGoogleSignIn(final long token, String serverClientId, String nonce) {
        try {
            final ClassLoader cl = getClassLoader();
            Class<?> managerClass = Class.forName("androidx.credentials.CredentialManager", true, cl);
            // CredentialManager.create is a static method of an interface,
            // which d8 moves to a generated class when it dexes for an API
            // level below 24, as the packager does: reflection does not find
            // it there. The Kotlin companion object carries the same create as
            // an ordinary method.
            Object companion = managerClass.getField("Companion").get(null);
            Object manager = companion.getClass().getMethod("create", Context.class).invoke(companion, this);

            // The "Sign in with Google" button flow, not GetGoogleIdOption's
            // bottom sheet: the sheet is Google's automatic prompt, and after
            // a user dismisses it a few times it stops showing for a while and
            // reports NoCredentialException instead (measured on #1042). An app
            // calls Authenticate when its user asked to sign in, so the dialog
            // always shows, with every account on the device.
            Class<?> optionBuilder = Class.forName(
                    "com.google.android.libraries.identity.googleid.GetSignInWithGoogleOption$Builder", true, cl);
            Object ob = optionBuilder.getConstructor(String.class).newInstance(serverClientId);
            optionBuilder.getMethod("setNonce", String.class).invoke(ob, nonce);
            Object option = optionBuilder.getMethod("build").invoke(ob);

            Class<?> optionClass = Class.forName("androidx.credentials.CredentialOption", true, cl);
            Class<?> requestBuilder = Class.forName("androidx.credentials.GetCredentialRequest$Builder", true, cl);
            Object rb = requestBuilder.getConstructor().newInstance();
            requestBuilder.getMethod("addCredentialOption", optionClass).invoke(rb, option);
            Object request = requestBuilder.getMethod("build").invoke(rb);

            Class<?> requestClass = Class.forName("androidx.credentials.GetCredentialRequest", true, cl);
            Class<?> callbackClass = Class.forName("androidx.credentials.CredentialManagerCallback", true, cl);
            Object callback = java.lang.reflect.Proxy.newProxyInstance(cl, new Class<?>[] {callbackClass},
                    new java.lang.reflect.InvocationHandler() {
                        @Override
                        public Object invoke(Object proxy, java.lang.reflect.Method m, Object[] args) {
                            switch (m.getName()) {
                                case "onResult":
                                    authGoogleResult(token, args[0], cl);
                                    return null;
                                case "onError":
                                    authGoogleError(token, args[0]);
                                    return null;
                                case "hashCode":
                                    return System.identityHashCode(proxy);
                                case "equals":
                                    return proxy == args[0];
                                case "toString":
                                    return "BelluiAuthGoogleCallback";
                                default:
                                    return null;
                            }
                        }
                    });

            // The callback only hands its result to Go, so it runs on whichever
            // thread Credential Manager completes on.
            java.util.concurrent.Executor direct = new java.util.concurrent.Executor() {
                @Override
                public void execute(Runnable r) {
                    r.run();
                }
            };
            managerClass.getMethod("getCredentialAsync", Context.class, requestClass,
                    android.os.CancellationSignal.class, java.util.concurrent.Executor.class, callbackClass)
                    .invoke(manager, this, request, new android.os.CancellationSignal(), direct, callback);
        } catch (ClassNotFoundException e) {
            authGoogleDone(token, AUTH_MISSING_LIBRARIES, "", "", "", e.getMessage());
        } catch (Throwable e) {
            Throwable cause = e instanceof java.lang.reflect.InvocationTargetException && e.getCause() != null
                    ? e.getCause() : e;
            authGoogleDone(token, AUTH_FAILED, "", "", "", cause.toString());
        }
    }

    private static void authGoogleResult(long token, Object response, ClassLoader cl) {
        try {
            Object cred = response.getClass().getMethod("getCredential").invoke(response);
            String type = (String) cred.getClass().getMethod("getType").invoke(cred);
            if (!AUTH_GOOGLE_ID_TOKEN_TYPE.equals(type) && !AUTH_GOOGLE_SIWG_TOKEN_TYPE.equals(type)) {
                authGoogleDone(token, AUTH_FAILED, "", "", "", "unexpected credential type " + type);
                return;
            }
            Bundle data = (Bundle) cred.getClass().getMethod("getData").invoke(cred);
            Class<?> googleCred = Class.forName(
                    "com.google.android.libraries.identity.googleid.GoogleIdTokenCredential", true, cl);
            Object g = googleCred.getMethod("createFrom", Bundle.class).invoke(null, data);
            String idToken = (String) googleCred.getMethod("getIdToken").invoke(g);
            String email = (String) googleCred.getMethod("getId").invoke(g);
            String name = (String) googleCred.getMethod("getDisplayName").invoke(g);
            authGoogleDone(token, AUTH_OK, idToken, email != null ? email : "", name != null ? name : "", "");
        } catch (Throwable e) {
            Throwable cause = e instanceof java.lang.reflect.InvocationTargetException && e.getCause() != null
                    ? e.getCause() : e;
            authGoogleDone(token, AUTH_FAILED, "", "", "", cause.toString());
        }
    }

    private static void authGoogleError(long token, Object err) {
        String name = err.getClass().getName();
        if (name.equals("androidx.credentials.exceptions.GetCredentialCancellationException")) {
            authGoogleDone(token, AUTH_CANCELLED, "", "", "", "");
            return;
        }
        authGoogleDone(token, AUTH_FAILED, "", "", "", err.toString());
    }
}
