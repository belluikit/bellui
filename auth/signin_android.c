//go:build android

// JNI plumbing for sign-in on Android (#1042). The Java half lives in
// GoNativeActivity.java, which reaches Credential Manager by reflection. This
// file calls its static entry point and implements the native method it
// reports back through. JNI binds that method by name across the process
// image, so defining it here, in the optional auth package, leaves it unbound
// in an app that never imports auth, which also never starts a sign-in.

#include <jni.h>
#include <stdbool.h>
#include <stdint.h>

#include "_cgo_export.h"

static jclass authClass;
static jmethodID authGoogleSignInMethod;

// belluiAuthInit caches the activity class and its sign-in entry point. ctx is
// the activity, so its class is looked up from it rather than through
// FindClass, which on a JNI thread searches the wrong class loader. It returns
// false when the class has no entry point: an app built against an older
// embedded dex.
bool belluiAuthInit(uintptr_t jniEnv, uintptr_t ctx) {
    JNIEnv *env = (JNIEnv *)jniEnv;
    if (authClass != NULL) {
        return true;
    }
    jclass local = (*env)->GetObjectClass(env, (jobject)ctx);
    if (local == NULL) {
        (*env)->ExceptionClear(env);
        return false;
    }
    jmethodID m = (*env)->GetStaticMethodID(env, local, "authGoogleSignIn",
                                            "(JLjava/lang/String;Ljava/lang/String;)V");
    if (m == NULL) {
        (*env)->ExceptionClear(env);
        (*env)->DeleteLocalRef(env, local);
        return false;
    }
    authClass = (jclass)(*env)->NewGlobalRef(env, local);
    (*env)->DeleteLocalRef(env, local);
    authGoogleSignInMethod = m;
    return true;
}

void belluiAuthGoogleSignIn(uintptr_t jniEnv, uint64_t token, const char *serverClientID,
                            const char *nonce) {
    JNIEnv *env = (JNIEnv *)jniEnv;
    jstring id = (*env)->NewStringUTF(env, serverClientID);
    jstring n = (*env)->NewStringUTF(env, nonce);
    (*env)->CallStaticVoidMethod(env, authClass, authGoogleSignInMethod, (jlong)token, id, n);
    (*env)->ExceptionClear(env);
    (*env)->DeleteLocalRef(env, id);
    (*env)->DeleteLocalRef(env, n);
}

// Sign in with Apple's web page (#1776). Its entry points are looked up apart
// from Google's, so an app built against a dex that has Google's and not
// these reports that, instead of calling a method that is not there.
static jmethodID authWebSignInMethod;
static jmethodID authWebCancelMethod;

bool belluiAuthWebInit(uintptr_t jniEnv, uintptr_t ctx) {
    JNIEnv *env = (JNIEnv *)jniEnv;
    if (authWebSignInMethod != NULL) {
        return true;
    }
    jclass local = (*env)->GetObjectClass(env, (jobject)ctx);
    if (local == NULL) {
        (*env)->ExceptionClear(env);
        return false;
    }
    jmethodID in = (*env)->GetStaticMethodID(env, local, "authWebSignIn",
                                             "(JLjava/lang/String;Ljava/lang/String;)V");
    if (in == NULL) {
        (*env)->ExceptionClear(env);
        (*env)->DeleteLocalRef(env, local);
        return false;
    }
    jmethodID cancel = (*env)->GetStaticMethodID(env, local, "authWebCancel", "(J)V");
    if (cancel == NULL) {
        (*env)->ExceptionClear(env);
        (*env)->DeleteLocalRef(env, local);
        return false;
    }
    if (authClass == NULL) {
        authClass = (jclass)(*env)->NewGlobalRef(env, local);
    }
    (*env)->DeleteLocalRef(env, local);
    authWebCancelMethod = cancel;
    authWebSignInMethod = in;
    return true;
}

void belluiAuthWebSignIn(uintptr_t jniEnv, uint64_t token, const char *url, const char *state) {
    JNIEnv *env = (JNIEnv *)jniEnv;
    jstring u = (*env)->NewStringUTF(env, url);
    jstring s = (*env)->NewStringUTF(env, state);
    (*env)->CallStaticVoidMethod(env, authClass, authWebSignInMethod, (jlong)token, u, s);
    (*env)->ExceptionClear(env);
    (*env)->DeleteLocalRef(env, u);
    (*env)->DeleteLocalRef(env, s);
}

void belluiAuthWebCancel(uintptr_t jniEnv, uint64_t token) {
    JNIEnv *env = (JNIEnv *)jniEnv;
    if (authWebCancelMethod == NULL) {
        return;
    }
    (*env)->CallStaticVoidMethod(env, authClass, authWebCancelMethod, (jlong)token);
    (*env)->ExceptionClear(env);
}

// The Auth Tab, for an https redirect (#1792). Looked up apart from the
// Custom Tab's entry points, so an app built against a dex without it says
// so. Cancelling goes through belluiAuthWebCancel, which forgets either.
static jmethodID authTabSignInMethod;

bool belluiAuthTabInit(uintptr_t jniEnv, uintptr_t ctx) {
    JNIEnv *env = (JNIEnv *)jniEnv;
    if (authTabSignInMethod != NULL) {
        return true;
    }
    jclass local = (*env)->GetObjectClass(env, (jobject)ctx);
    if (local == NULL) {
        (*env)->ExceptionClear(env);
        return false;
    }
    jmethodID in = (*env)->GetStaticMethodID(env, local, "authTabSignIn",
                                             "(JLjava/lang/String;Ljava/lang/String;Ljava/lang/String;)V");
    (*env)->DeleteLocalRef(env, local);
    if (in == NULL) {
        (*env)->ExceptionClear(env);
        return false;
    }
    authTabSignInMethod = in;
    return true;
}

void belluiAuthTabSignIn(uintptr_t jniEnv, uint64_t token, const char *url, const char *host,
                         const char *path) {
    JNIEnv *env = (JNIEnv *)jniEnv;
    jstring u = (*env)->NewStringUTF(env, url);
    jstring h = (*env)->NewStringUTF(env, host);
    jstring p = (*env)->NewStringUTF(env, path);
    (*env)->CallStaticVoidMethod(env, authClass, authTabSignInMethod, (jlong)token, u, h, p);
    (*env)->ExceptionClear(env);
    (*env)->DeleteLocalRef(env, u);
    (*env)->DeleteLocalRef(env, h);
    (*env)->DeleteLocalRef(env, p);
}

static const char *chars(JNIEnv *env, jstring s) {
    return s ? (*env)->GetStringUTFChars(env, s, NULL) : "";
}

static void release(JNIEnv *env, jstring s, const char *c) {
    if (s) {
        (*env)->ReleaseStringUTFChars(env, s, c);
    }
}

JNIEXPORT void JNICALL Java_org_golang_app_GoNativeActivity_authGoogleDone(
    JNIEnv *env, jclass clazz, jlong token, jint status, jstring idToken, jstring email,
    jstring name, jstring err) {
    const char *t = chars(env, idToken), *e = chars(env, email), *nm = chars(env, name),
               *m = chars(env, err);
    belluiAuthGoogleDone((uint64_t)token, status, (char *)t, (char *)e, (char *)nm, (char *)m);
    release(env, idToken, t);
    release(env, email, e);
    release(env, name, nm);
    release(env, err, m);
}

JNIEXPORT void JNICALL Java_org_golang_app_GoNativeActivity_authWebDone(
    JNIEnv *env, jclass clazz, jlong token, jint status, jstring returned, jstring err) {
    const char *u = chars(env, returned), *m = chars(env, err);
    belluiAuthWebDone((uint64_t)token, status, (char *)u, (char *)m);
    release(env, returned, u);
    release(env, err, m);
}
