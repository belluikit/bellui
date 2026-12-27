//go:build android

package app

/*
#include <jni.h>
#include <stdint.h>

// belluiForcesRTL asks TextUtils for the layout direction of Locale.ROOT. That
// locale has no direction of its own, so the answer is right-to-left only while
// the "Force RTL layout direction" developer option is on (#1912). It returns
// -1 when Java cannot be asked.
static int belluiForcesRTL(uintptr_t jni_env) {
	JNIEnv *env = (JNIEnv *)jni_env;
	int forced = -1;

	jclass locale = (*env)->FindClass(env, "java/util/Locale");
	jclass utils = locale == NULL ? NULL : (*env)->FindClass(env, "android/text/TextUtils");
	jfieldID rootID = utils == NULL ? NULL : (*env)->GetStaticFieldID(env, locale, "ROOT", "Ljava/util/Locale;");
	jmethodID dirID = rootID == NULL ? NULL : (*env)->GetStaticMethodID(env, utils,
		"getLayoutDirectionFromLocale", "(Ljava/util/Locale;)I");
	if (dirID != NULL) {
		jobject root = (*env)->GetStaticObjectField(env, locale, rootID);
		jint dir = (*env)->CallStaticIntMethod(env, utils, dirID, root);
		if (!(*env)->ExceptionCheck(env)) {
			forced = dir == 1; // View.LAYOUT_DIRECTION_RTL
		}
		(*env)->DeleteLocalRef(env, root);
	}
	if ((*env)->ExceptionCheck(env)) {
		(*env)->ExceptionClear(env);
	}
	if (utils != NULL) {
		(*env)->DeleteLocalRef(env, utils);
	}
	if (locale != NULL) {
		(*env)->DeleteLocalRef(env, locale);
	}
	return forced;
}
*/
import "C"

import (
	"errors"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/mobileinit"
)

// ForcesRTL reports whether the device's "Force RTL layout direction"
// developer option is on (#1912). It must not be called before
// [mobileinit.HasJVM] reports true.
func ForcesRTL() (bool, error) {
	forced := C.int(-1)
	err := mobileinit.RunOnJVM(func(_, env, _ uintptr) error {
		forced = C.belluiForcesRTL(C.uintptr_t(env))
		return nil
	})
	if err != nil {
		return false, err
	}
	if forced < 0 {
		return false, errors.New("TextUtils.getLayoutDirectionFromLocale is not available")
	}
	return forced == 1, nil
}
