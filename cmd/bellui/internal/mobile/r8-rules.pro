# Keep rules every bellui release build gives R8 (bellui#2099), before the
# libraries' own, aapt2's and the app's android/proguard-rules.pro.

# The Android Gradle plugin's defaults (proguard-common.txt in AGP 8.7.3,
# Apache-2.0), which an app built with Gradle gets without asking.
-keepattributes AnnotationDefault,
                EnclosingMethod,
                InnerClasses,
                RuntimeVisibleAnnotations,
                RuntimeVisibleParameterAnnotations,
                RuntimeVisibleTypeAnnotations,
                Signature
-keep public class com.google.vending.licensing.ILicensingService
-keep public class com.android.vending.licensing.ILicensingService
-keep public class com.google.android.vending.licensing.ILicensingService
-dontnote com.android.vending.licensing.ILicensingService
-dontnote com.google.vending.licensing.ILicensingService
-dontnote com.google.android.vending.licensing.ILicensingService
-keepclasseswithmembernames,includedescriptorclasses class * {
    native <methods>;
}
-keepclassmembers public class * extends android.view.View {
    void set*(***);
    *** get*();
}
-keepclassmembers class * extends android.app.Activity {
    public void *(android.view.View);
}
-keepclassmembers enum * {
    public static **[] values();
    public static ** valueOf(java.lang.String);
}
-keepclassmembers class * implements android.os.Parcelable {
    public static final ** CREATOR;
}
-keepclassmembers class * {
    @android.webkit.JavascriptInterface <methods>;
}
-dontnote android.support.**
-dontnote androidx.**
-dontwarn android.support.**
-dontwarn androidx.**
-keep class android.support.annotation.Keep
-keep @android.support.annotation.Keep class * {*;}
-keepclasseswithmembers class * {
    @android.support.annotation.Keep <methods>;
}
-keepclasseswithmembers class * {
    @android.support.annotation.Keep <fields>;
}
-keepclasseswithmembers class * {
    @android.support.annotation.Keep <init>(...);
}
-dontnote org.apache.http.**
-dontnote android.net.http.**
-dontnote java.lang.invoke.**
-allowaccessmodification

# bellui's activity: the native code calls into it by name over JNI.
-keep class org.golang.app.** { *; }

# Google sign-in: the activity reaches Credential Manager and Google's ID
# library by reflection (doAuthGoogleSignIn), so nothing R8 reads names them.
# TestEveryClassTheActivityLoadsByNameIsKept reads the Java for the names.
-keep class androidx.credentials.CredentialManager { *; }
-keep class androidx.credentials.CredentialManager$Companion { *; }
-keep class androidx.credentials.CredentialOption { *; }
-keep class androidx.credentials.GetCredentialRequest { *; }
-keep class androidx.credentials.GetCredentialRequest$Builder { *; }
-keep interface androidx.credentials.CredentialManagerCallback { *; }
-keep class androidx.credentials.GetCredentialResponse { *; }
-keep class androidx.credentials.Credential { *; }
-keep class * extends androidx.credentials.Credential { *; }
# authGoogleError compares the error's class name with this one. Other errors
# reach Go only as text, with R8's names (retrace reads them).
-keepnames class androidx.credentials.exceptions.GetCredentialCancellationException
-keep class com.google.android.libraries.identity.googleid.GetSignInWithGoogleOption$Builder { *; }
-keep class com.google.android.libraries.identity.googleid.GoogleIdTokenCredential { *; }
