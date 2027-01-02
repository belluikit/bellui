// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build android

#include <android/log.h>
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <stdint.h>
#include <stdbool.h>
#include <string.h>
#include <time.h>
#include "_cgo_export.h"

#define LOG_INFO(...) __android_log_print(ANDROID_LOG_INFO, "Bellui", __VA_ARGS__)
#define LOG_FATAL(...) __android_log_print(ANDROID_LOG_FATAL, "Bellui", __VA_ARGS__)

static jclass current_class;

static jclass find_class(JNIEnv *env, const char *class_name) {
	jclass clazz = (*env)->FindClass(env, class_name);
	if (clazz == NULL) {
		(*env)->ExceptionClear(env);
		LOG_FATAL("cannot find %s", class_name);
		return NULL;
	}
	return clazz;
}

static jmethodID find_method(JNIEnv *env, jclass clazz, const char *name, const char *sig) {
	jmethodID m = (*env)->GetMethodID(env, clazz, name, sig);
	if (m == 0) {
		(*env)->ExceptionClear(env);
		LOG_FATAL("cannot find method %s %s", name, sig);
		return 0;
	}
	return m;
}

static jmethodID find_static_method(JNIEnv *env, jclass clazz, const char *name, const char *sig) {
	jmethodID m = (*env)->GetStaticMethodID(env, clazz, name, sig);
	if (m == 0) {
		(*env)->ExceptionClear(env);
		LOG_FATAL("cannot find method %s %s", name, sig);
		return 0;
	}
	return m;
}

static jmethodID key_rune_method;
static jmethodID show_keyboard_method;
static jmethodID show_message_method;
static jmethodID hide_keyboard_method;
static jmethodID set_keyboard_state_method;
static jmethodID set_system_bar_icons_method;
static jmethodID keyboard_editor_changed_method;
static jmethodID show_file_open_method;
static jmethodID show_file_open_multi_method;
static jmethodID show_file_save_method;
static jmethodID finish_method;
static jmethodID show_edit_menu_method;
static jmethodID hide_edit_menu_method;

// The device's Android API level, from the activity (#2034).
int belluiSdkVersion;

// changingConfigurations reports whether activity is being destroyed only to
// be re-created for a configuration change it does not handle itself (#1786).
// Called from onDestroy, on the main thread whose env the activity carries.
bool changingConfigurations(ANativeActivity *activity) {
	JNIEnv *env = activity->env;
	jclass cls = (*env)->GetObjectClass(env, activity->clazz);
	jmethodID m = find_method(env, cls, "isChangingConfigurations", "()Z");
	if (m == 0) {
		return false;
	}
	jboolean changing = (*env)->CallBooleanMethod(env, activity->clazz, m);
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionClear(env);
		return false;
	}
	return changing == JNI_TRUE;
}

jint JNI_OnLoad(JavaVM* vm, void* reserved) {
	JNIEnv* env;
	if ((*vm)->GetEnv(vm, (void**)&env, JNI_VERSION_1_6) != JNI_OK) {
		return -1;
	}

	return JNI_VERSION_1_6;
}

// The pixels one mouse wheel notch scrolls, from ViewConfiguration, so a
// wheel scrolls as far as it does in the device's other apps (#1510). Before
// API 26, which has no public getter, it is Android's default
// config_verticalScrollFactor, 64dp.
float scroll_factor_v = 0;
float scroll_factor_h = 0;

static float display_density(JNIEnv *env, jobject ctx) {
	float density = 1;
	jclass cc = (*env)->GetObjectClass(env, ctx);
	jmethodID getres = (*env)->GetMethodID(env, cc, "getResources", "()Landroid/content/res/Resources;");
	jobject res = getres ? (*env)->CallObjectMethod(env, ctx, getres) : NULL;
	if (res != NULL) {
		jclass rc = (*env)->GetObjectClass(env, res);
		jmethodID getdm = (*env)->GetMethodID(env, rc, "getDisplayMetrics", "()Landroid/util/DisplayMetrics;");
		jobject dm = getdm ? (*env)->CallObjectMethod(env, res, getdm) : NULL;
		if (dm != NULL) {
			jclass dc = (*env)->GetObjectClass(env, dm);
			jfieldID f = (*env)->GetFieldID(env, dc, "density", "F");
			if (f) {
				density = (*env)->GetFloatField(env, dm, f);
			}
		}
	}
	(*env)->ExceptionClear(env);
	return density;
}

static float scroll_factor(JNIEnv *env, jclass vc, jobject cfg, const char *name) {
	jmethodID m = (*env)->GetMethodID(env, vc, name, "()F");
	if (m == 0) {
		(*env)->ExceptionClear(env);
		return 0;
	}
	return (*env)->CallFloatMethod(env, cfg, m);
}

static void lookupScrollFactors(JNIEnv *env, jobject ctx);

static void initScrollFactors(JNIEnv *env, jobject ctx) {
	lookupScrollFactors(env, ctx);
	if (scroll_factor_v <= 0 || scroll_factor_h <= 0) {
		float step = 64 * display_density(env, ctx);
		scroll_factor_v = scroll_factor_v > 0 ? scroll_factor_v : step;
		scroll_factor_h = scroll_factor_h > 0 ? scroll_factor_h : step;
	}
}

static void lookupScrollFactors(JNIEnv *env, jobject ctx) {
	jclass vc = (*env)->FindClass(env, "android/view/ViewConfiguration");
	if (vc == NULL) {
		(*env)->ExceptionClear(env);
		return;
	}
	jmethodID get = (*env)->GetStaticMethodID(env, vc, "get", "(Landroid/content/Context;)Landroid/view/ViewConfiguration;");
	if (get == 0) {
		(*env)->ExceptionClear(env);
		return;
	}
	jobject cfg = (*env)->CallStaticObjectMethod(env, vc, get, ctx);
	if (cfg == NULL) {
		(*env)->ExceptionClear(env);
		return;
	}
	scroll_factor_v = scroll_factor(env, vc, cfg, "getScaledVerticalScrollFactor");
	scroll_factor_h = scroll_factor(env, vc, cfg, "getScaledHorizontalScrollFactor");
	(*env)->DeleteLocalRef(env, cfg);
	(*env)->DeleteLocalRef(env, vc);
}

// motionClassification is AMotionEvent_getClassification, which is API 33,
// looked up at run time so the library still loads on older Androids. Android
// 14 marks a touchpad's two-finger scroll with it (#1510).
int32_t motionClassification(AInputEvent* e) {
	static int32_t (*get)(const AInputEvent*) = NULL;
	static int looked = 0;
	if (!looked) {
		looked = 1;
		get = dlsym(RTLD_DEFAULT, "AMotionEvent_getClassification");
	}
	return get ? get(e) : 0;
}

// motionAge is how long ago the motion event e happened, in nanoseconds: now
// on CLOCK_MONOTONIC, the time base of AMotionEvent_getEventTime
// (System.nanoTime's), less the event's own time (#752).
int64_t motionAge(AInputEvent* e) {
	struct timespec ts;
	clock_gettime(CLOCK_MONOTONIC, &ts);
	return (int64_t)ts.tv_sec * 1000000000LL + ts.tv_nsec - AMotionEvent_getEventTime(e);
}

static int main_running = 0;

// ensure we refresh context on resume in case something has changed...
void onResume(ANativeActivity *activity) {
	JNIEnv* env = activity->env;
	setCurrentContext(activity->vm, (*env)->NewGlobalRef(env, activity->clazz));
	activityResumed();
}

void onStart(ANativeActivity *activity) {}

// onPause and onStop report the background as it happens (#673). The native
// window can outlive both (a translucent activity over this one never
// destroys it), so the window-destroyed path alone reported it late or never.
void onPause(ANativeActivity *activity) { activityPaused(activity); }
void onStop(ANativeActivity *activity) { activityStopped(activity); }

// Entry point from our subclassed NativeActivity.
//
// By here, the Go runtime has been initialized (as we are running in
// -buildmode=c-shared) but the first time it is called, Go's main.main
// hasn't been called yet.
//
// The Activity may be created and destroyed multiple times throughout
// the life of a single process. Each time, onCreate is called.
void ANativeActivity_onCreate(ANativeActivity *activity, void* savedState, size_t savedStateSize) {
	if (!main_running) {
		JNIEnv* env = activity->env;

		// Note that activity->clazz is mis-named.
		current_class = (*env)->GetObjectClass(env, activity->clazz);
		current_class = (*env)->NewGlobalRef(env, current_class);
		key_rune_method = find_static_method(env, current_class, "getRune", "(III)I");
		show_keyboard_method = find_static_method(env, current_class, "showKeyboard", "(I)V");
		hide_keyboard_method = find_static_method(env, current_class, "hideKeyboard", "()V");
		set_keyboard_state_method = find_static_method(env, current_class, "setKeyboardState", "(Ljava/lang/String;II)V");
		set_system_bar_icons_method = find_static_method(env, current_class, "setSystemBarIcons", "(Z)V");
		keyboard_editor_changed_method = find_static_method(env, current_class, "keyboardEditorChanged", "()V");
		show_edit_menu_method = find_static_method(env, current_class, "showEditMenu", "(ILjava/lang/String;IIII)V");
		show_message_method = find_static_method(env, current_class, "showMessage", "(Ljava/lang/String;)V");
		hide_edit_menu_method = find_static_method(env, current_class, "hideEditMenu", "()V");
		belluiSdkVersion = activity->sdkVersion;
		show_file_open_method = find_static_method(env, current_class, "showFileOpen", "(Ljava/lang/String;)V");
		show_file_open_multi_method = find_static_method(env, current_class, "showFileOpenMulti", "(Ljava/lang/String;)V");
		show_file_save_method = find_static_method(env, current_class, "showFileSave", "(Ljava/lang/String;Ljava/lang/String;)V");
		finish_method = find_method(env, current_class, "finishActivity", "()V");

		setCurrentContext(activity->vm, (*env)->NewGlobalRef(env, activity->clazz));
		initScrollFactors(env, activity->clazz);

		jmethodID getfilesdir = find_method(env, current_class, "getFilesDir", "()Ljava/io/File;");
		jobject filesdirfile = (jobject)(*env)->CallObjectMethod(env, activity->clazz, getfilesdir, NULL);
		jclass file_class = (*env)->GetObjectClass(env, filesdirfile);
		jmethodID getabsolutepath = find_method(env, file_class, "getAbsolutePath", "()Ljava/lang/String;");
		jstring jpath = (jstring)(*env)->CallObjectMethod(env, filesdirfile, getabsolutepath, NULL);
		const char* filesdir = (*env)->GetStringUTFChars(env, jpath, NULL);

		// Set FILESDIR
		if (setenv("FILESDIR", filesdir, 1) != 0) {
			LOG_INFO("setenv(\"FILESDIR\", \"%s\", 1) failed: %d", activity->internalDataPath, errno);
		}
		(*env)->ReleaseStringUTFChars(env, jpath, filesdir);

		// Set TMPDIR.
		jmethodID gettmpdir = find_method(env, current_class, "getTmpdir", "()Ljava/lang/String;");
		jpath = (jstring)(*env)->CallObjectMethod(env, activity->clazz, gettmpdir, NULL);
		const char* tmpdir = (*env)->GetStringUTFChars(env, jpath, NULL);
		if (setenv("TMPDIR", tmpdir, 1) != 0) {
			LOG_INFO("setenv(\"TMPDIR\", \"%s\", 1) failed: %d", tmpdir, errno);
		}
		(*env)->ReleaseStringUTFChars(env, jpath, tmpdir);

		// Call the Go main.main.
		uintptr_t mainPC = (uintptr_t)dlsym(RTLD_DEFAULT, "main.main");
		if (!mainPC) {
			LOG_FATAL("missing main.main");
		}
		callMain(mainPC);
		main_running = 1;
	}

	// These functions match the methods on Activity, described at
	// http://developer.android.com/reference/android/app/Activity.html
	//
	// Note that onNativeWindowResized is not called on resize. Avoid it.
	// https://code.google.com/p/android/issues/detail?id=180645
	activity->callbacks->onStart = onStart;
	activity->callbacks->onResume = onResume;
	activity->callbacks->onSaveInstanceState = onSaveInstanceState;
	activity->callbacks->onPause = onPause;
	activity->callbacks->onStop = onStop;
	activity->callbacks->onDestroy = onDestroy;
	activity->callbacks->onWindowFocusChanged = onWindowFocusChanged;
	activity->callbacks->onNativeWindowCreated = onNativeWindowCreated;
	activity->callbacks->onNativeWindowRedrawNeeded = onNativeWindowRedrawNeeded;
	activity->callbacks->onNativeWindowDestroyed = onNativeWindowDestroyed;
	activity->callbacks->onInputQueueCreated = onInputQueueCreated;
	activity->callbacks->onInputQueueDestroyed = onInputQueueDestroyed;
	activity->callbacks->onConfigurationChanged = onConfigurationChanged;
	activity->callbacks->onLowMemory = onLowMemory;

	onCreate(activity);
}

// TODO(crawshaw): Test configuration on more devices.
static const EGLint RGB_888[] = {
	EGL_RENDERABLE_TYPE, EGL_OPENGL_ES2_BIT,
	EGL_SURFACE_TYPE, EGL_WINDOW_BIT,
	EGL_BLUE_SIZE, 8,
	EGL_GREEN_SIZE, 8,
	EGL_RED_SIZE, 8,
	EGL_DEPTH_SIZE, 16,
	EGL_CONFIG_CAVEAT, EGL_NONE,
	EGL_NONE
};

EGLDisplay display = NULL;
EGLSurface surface = NULL;
EGLContext context = NULL;

static char* initEGLDisplay() {
	display = eglGetDisplay(EGL_DEFAULT_DISPLAY);
	if (!eglInitialize(display, 0, 0)) {
		return "EGL initialize failed";
	}
	return NULL;
}

char* createEGLSurface(ANativeWindow* window) {
	char* err;
	EGLint numConfigs, format;
	EGLConfig config;

	if (display == 0) {
		if ((err = initEGLDisplay()) != NULL) {
			return err;
		}
	}

	if (!eglChooseConfig(display, RGB_888, &config, 1, &numConfigs)) {
		return "EGL choose RGB_888 config failed";
	}
	if (numConfigs <= 0) {
		return "EGL no config found";
	}

	eglGetConfigAttrib(display, config, EGL_NATIVE_VISUAL_ID, &format);
	if (ANativeWindow_setBuffersGeometry(window, 0, 0, format) != 0) {
		return "EGL set buffers geometry failed";
	}

	surface = eglCreateWindowSurface(display, config, window, NULL);
	if (surface == EGL_NO_SURFACE) {
		return "EGL create surface failed";
	}

    if (context == NULL) {
        const EGLint contextAttribs[] = { EGL_CONTEXT_CLIENT_VERSION, 2, EGL_NONE };
        context = eglCreateContext(display, config, EGL_NO_CONTEXT, contextAttribs);
    }

	if (eglMakeCurrent(display, surface, surface, context) == EGL_FALSE) {
		return "eglMakeCurrent failed";
	}
	return NULL;
}

char* destroyEGLSurface() {
	if (!eglDestroySurface(display, surface)) {
		return "EGL destroy surface failed";
	}
	return NULL;
}

void finish(JNIEnv* env, jobject ctx) {
    (*env)->CallVoidMethod(
        env,
        ctx,
        finish_method);
}

int32_t getKeyRune(JNIEnv* env, AInputEvent* e) {
	return (int32_t)(*env)->CallStaticIntMethod(
		env,
		current_class,
		key_rune_method,
		AInputEvent_getDeviceId(e),
		AKeyEvent_getKeyCode(e),
		AKeyEvent_getMetaState(e)
	);
}

// KeyCharacterMap.getDeadChar, a class of the platform's, so it needs no Java
// of ours.
int32_t deadChar(JNIEnv* env, int32_t accent, int32_t c) {
	jclass map = (*env)->FindClass(env, "android/view/KeyCharacterMap");
	jmethodID get = map == NULL ? NULL : (*env)->GetStaticMethodID(env, map, "getDeadChar", "(II)I");
	int32_t r = get == NULL ? 0 : (int32_t)(*env)->CallStaticIntMethod(env, map, get, accent, c);
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionClear(env);
		r = 0;
	}
	if (map != NULL) {
		(*env)->DeleteLocalRef(env, map);
	}
	return r;
}

void showKeyboard(JNIEnv* env, int keyboardType) {
	(*env)->CallStaticVoidMethod(
		env,
		current_class,
		show_keyboard_method,
		keyboardType
	);
}

void hideKeyboard(JNIEnv* env) {
	(*env)->CallStaticVoidMethod(
		env,
		current_class,
		hide_keyboard_method
	);
}

void keyboardEditorChanged(JNIEnv* env) {
	(*env)->CallStaticVoidMethod(
		env,
		current_class,
		keyboard_editor_changed_method
	);
}

// showEditMenu shows Android's floating text toolbar with labels, one per
// line, for the rectangle at x, y of size w×h in screen pixels (#2034).
void showEditMenu(JNIEnv* env, int menu, char* labels, int x, int y, int w, int h) {
	jstring jlabels = (*env)->NewStringUTF(env, labels);
	(*env)->CallStaticVoidMethod(env, current_class, show_edit_menu_method, menu, jlabels, x, y, w, h);
	(*env)->DeleteLocalRef(env, jlabels);
}

void hideEditMenu(JNIEnv* env) {
	(*env)->CallStaticVoidMethod(env, current_class, hide_edit_menu_method);
}

// showMessage shows text in a dialog of Android's own (#2144).
void showMessage(JNIEnv* env, char* text) {
	jstring jtext = (*env)->NewStringUTF(env, text);
	(*env)->CallStaticVoidMethod(env, current_class, show_message_method, jtext);
	(*env)->DeleteLocalRef(env, jtext);
}

void Java_org_golang_app_GoNativeActivity_editMenuAction(JNIEnv *env, jclass clazz, jint menu, jint index) {
	editMenuAction(menu, index);
}

void Java_org_golang_app_GoNativeActivity_editMenuDismissed(JNIEnv *env, jclass clazz, jint menu) {
	editMenuDismissed(menu);
}

void setSystemBarIcons(JNIEnv* env, bool dark) {
	(*env)->CallStaticVoidMethod(env, current_class, set_system_bar_icons_method, (jboolean)dark);
}

void setKeyboardState(JNIEnv* env, char* text, int selStart, int selEnd) {
	jstring jtext = (*env)->NewStringUTF(env, text);
	(*env)->CallStaticVoidMethod(
		env,
		current_class,
		set_keyboard_state_method,
		jtext,
		selStart,
		selEnd
	);
	(*env)->DeleteLocalRef(env, jtext);
}

void showFileOpen(JNIEnv* env, char* mimes) {
    jstring mimesJString = (*env)->NewStringUTF(env, mimes);
    (*env)->CallStaticVoidMethod(
		env,
		current_class,
		show_file_open_method,
		mimesJString
	);
}

void showFileOpenMulti(JNIEnv* env, char* mimes) {
    jstring mimesJString = (*env)->NewStringUTF(env, mimes);
    (*env)->CallStaticVoidMethod(
		env,
		current_class,
		show_file_open_multi_method,
		mimesJString
	);
}

void showFileSave(JNIEnv* env, char* mimes, char* filename) {
    jstring mimesJString = (*env)->NewStringUTF(env, mimes);
    jstring filenameJString = (*env)->NewStringUTF(env, filename);
    (*env)->CallStaticVoidMethod(
		env,
		current_class,
		show_file_save_method,
		mimesJString,
		filenameJString
	);
}

void Java_org_golang_app_GoNativeActivity_filePickerReturned(JNIEnv *env, jclass clazz, jstring str) {
    const char* cstr = (*env)->GetStringUTFChars(env, str, JNI_FALSE);
	filePickerReturned((char*)cstr);
	// The Go side copies the string before returning (C.GoString).
	(*env)->ReleaseStringUTFChars(env, str, cstr);
}

void Java_org_golang_app_GoNativeActivity_filePickerMultiReturned(JNIEnv *env, jclass clazz, jstring str) {
    const char* cstr = (*env)->GetStringUTFChars(env, str, JNI_FALSE);
	filePickerMultiReturned((char*)cstr);
	// The Go side copies the string before returning (C.GoString).
	(*env)->ReleaseStringUTFChars(env, str, cstr);
}

void Java_org_golang_app_GoNativeActivity_insetsChanged(JNIEnv *env, jclass clazz, int top, int bottom, int left, int right) {
    insetsChanged(top, bottom, left, right);
}

void Java_org_golang_app_GoNativeActivity_keyboardTyped(JNIEnv *env, jclass clazz, jstring str) {
    const char* cstr = (*env)->GetStringUTFChars(env, str, JNI_FALSE);
	keyboardTyped((char*)cstr);
	// The Go side copies the string before returning (C.GoString).
	(*env)->ReleaseStringUTFChars(env, str, cstr);
}

void Java_org_golang_app_GoNativeActivity_keyboardDone(JNIEnv *env, jclass clazz) {
	keyboardDone();
}

void Java_org_golang_app_GoNativeActivity_keyboardDismissed(JNIEnv *env, jclass clazz) {
	keyboardDismissed();
}

void Java_org_golang_app_GoNativeActivity_keyboardReplace(JNIEnv *env, jclass clazz, jint start, jint end, jstring str) {
    const char* cstr = (*env)->GetStringUTFChars(env, str, JNI_FALSE);
	keyboardReplace((int)start, (int)end, (char*)cstr);
    (*env)->ReleaseStringUTFChars(env, str, cstr);
}

void Java_org_golang_app_GoNativeActivity_keyboardComposing(JNIEnv *env, jclass clazz, jstring str, jint cursor) {
    const char* cstr = (*env)->GetStringUTFChars(env, str, JNI_FALSE);
	keyboardComposing((char*)cstr, (int)cursor);
	(*env)->ReleaseStringUTFChars(env, str, cstr);
}

void Java_org_golang_app_GoNativeActivity_keyboardComposeCommit(JNIEnv *env, jclass clazz, jstring str) {
    const char* cstr = (*env)->GetStringUTFChars(env, str, JNI_FALSE);
	keyboardComposeCommit((char*)cstr);
	(*env)->ReleaseStringUTFChars(env, str, cstr);
}

void Java_org_golang_app_GoNativeActivity_keyboardInputMethod(JNIEnv *env, jclass clazz, jstring str) {
    const char* cstr = (*env)->GetStringUTFChars(env, str, JNI_FALSE);
	keyboardInputMethod((char*)cstr);
	(*env)->ReleaseStringUTFChars(env, str, cstr);
}

void Java_org_golang_app_GoNativeActivity_keyboardDelete(JNIEnv *env, jclass clazz) {
    keyboardDelete();
}

void Java_org_golang_app_GoNativeActivity_keyboardArrow(JNIEnv *env, jclass clazz, jint code, jint metaState) {
    keyboardArrowKey((int)code, (int)metaState);
}

void Java_org_golang_app_GoNativeActivity_keyboardShortcut(JNIEnv *env, jclass clazz, jint keyCode, jint metaState) {
    keyboardShortcutKey((int)keyCode, (int)metaState);
}

void Java_org_golang_app_GoNativeActivity_keyboardSetSelection(JNIEnv *env, jclass clazz, jint start, jint end) {
    keyboardSetSelection((int)start, (int)end);
}

void Java_org_golang_app_GoNativeActivity_backPressed(JNIEnv *env, jclass clazz) {
    onBackPressed();
}

void Java_org_golang_app_GoNativeActivity_trimMemory(JNIEnv *env, jclass clazz, jint level) {
    onTrimMemory((int)level);
}

void Java_org_golang_app_GoNativeActivity_setDarkMode(JNIEnv *env, jclass clazz, jboolean dark) {
    setDarkMode((bool)dark);
}

void Java_org_golang_app_GoNativeActivity_accessibilityAction(JNIEnv *env, jclass clazz, jint id, jint kind) {
    onAccessibilityAction((int)id, (int)kind);
}

void Java_org_golang_app_GoNativeActivity_accessibilityFocusChanged(JNIEnv *env, jclass clazz, jint id, jboolean focused) {
    onAccessibilityFocusChanged((int)id, focused ? 1 : 0);
}

void Java_org_golang_app_GoNativeActivity_accessibilityActionScrollTo(JNIEnv *env, jclass clazz, jint id, jint row, jint col) {
    onAccessibilityScrollTo((int)id, (int)row, (int)col);
}

void Java_org_golang_app_GoNativeActivity_accessibilityTextAction(JNIEnv *env, jclass clazz, jint id, jint kind, jint a, jint b, jstring text) {
    const char* cstr = (*env)->GetStringUTFChars(env, text, JNI_FALSE);
    onAccessibilityTextAction((int)id, (int)kind, (int)a, (int)b, (char*)cstr);
    (*env)->ReleaseStringUTFChars(env, text, cstr);
}

void Java_org_golang_app_GoNativeActivity_setTouchExploration(JNIEnv *env, jclass clazz, jboolean enabled) {
    onSetTouchExploration(enabled ? 1 : 0);
}

void Java_org_golang_app_GoNativeActivity_openIntent(JNIEnv *env, jclass clazz, jstring str) {
    const char* cstr = (*env)->GetStringUTFChars(env, str, JNI_FALSE);
    onOpenIntent((char*)cstr);
    (*env)->ReleaseStringUTFChars(env, str, cstr);
}

void Java_org_golang_app_GoNativeActivity_notificationActivated(JNIEnv *env, jclass clazz, jlong token, jint action) {
    onNotificationActivated((long long)token, (int)action);
}
