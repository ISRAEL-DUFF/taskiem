package app.taskiem.taskiem

import android.content.Intent
import android.net.Uri
import android.provider.OpenableColumns
import io.flutter.embedding.android.FlutterFragmentActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

// A FlutterFragmentActivity: the phone's own unlock (local_auth, the app
// lock) shows its prompt as a fragment.
class MainActivity : FlutterFragmentActivity() {
    // lib/app/shared_files.dart: a file shared to Taskiem (a results sheet
    // from WhatsApp), kept until the app takes it. Up to 2 MB: a class's
    // sheet is far smaller, and the server takes no more.
    private var shared: Map<String, Any>? = null
    private var sharedChannel: MethodChannel? = null

    private fun keepShared(intent: Intent?): Boolean {
        if (intent?.action != Intent.ACTION_SEND) return false
        @Suppress("DEPRECATION")
        val uri = intent.getParcelableExtra<Uri>(Intent.EXTRA_STREAM) ?: return false
        var name = "sheet"
        try {
            contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { c ->
                if (c.moveToFirst()) name = c.getString(0) ?: name
            }
            val bytes = contentResolver.openInputStream(uri)?.use { s ->
                val out = java.io.ByteArrayOutputStream()
                val buf = ByteArray(16384)
                var total = 0
                while (true) {
                    val n = s.read(buf)
                    if (n < 0) break
                    total += n
                    if (total > 2 * 1024 * 1024 + 1) break
                    out.write(buf, 0, n)
                }
                out.toByteArray()
            } ?: return false
            shared = mapOf("name" to name, "type" to (intent.type ?: ""), "bytes" to bytes)
            return true
        } catch (_: Exception) {
            return false
        }
    }

    override fun onCreate(savedInstanceState: android.os.Bundle?) {
        super.onCreate(savedInstanceState)
        keepShared(intent)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        if (keepShared(intent)) sharedChannel?.invokeMethod("arrived", null)
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        sharedChannel = MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "taskiem/shared").also {
            it.setMethodCallHandler { call, result ->
                when (call.method) {
                    "take" -> {
                        result.success(shared)
                        shared = null
                    }
                    else -> result.notImplemented()
                }
            }
        }
        // lib/app/notify.dart: the server's Firebase values, kept for when the
        // phone starts the app for a notification (TaskiemApplication).
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "taskiem/notify").setMethodCallHandler { call, result ->
            when (call.method) {
                "keep" -> {
                    @Suppress("UNCHECKED_CAST")
                    TaskiemApplication.keep(applicationContext, call.arguments as? Map<String, String>)
                    result.success(null)
                }
                "clear" -> {
                    // Signing out: what this person was shown leaves the tray.
                    (getSystemService(NOTIFICATION_SERVICE) as android.app.NotificationManager).cancelAll()
                    result.success(null)
                }
                else -> result.notImplemented()
            }
        }
        // lib/app/lock.dart: with the app lock on, the app switcher shows no
        // picture of the screens (Android 13 and later), as WhatsApp's lock
        // does, without stopping screenshots or covering the app while it is
        // in front.
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "taskiem/window").setMethodCallHandler { call, result ->
            when (call.method) {
                "recents" -> {
                    val hide = call.arguments as? Boolean ?: false
                    if (android.os.Build.VERSION.SDK_INT >= 33) setRecentsScreenshotEnabled(!hide)
                    result.success(null)
                }
                // lib/app/links.dart openMailApp: the phone's email app at its
                // inbox (a password reset's link), not a new email.
                "mail" -> {
                    val open = android.content.Intent.makeMainSelectorActivity(
                        android.content.Intent.ACTION_MAIN,
                        android.content.Intent.CATEGORY_APP_EMAIL,
                    ).addFlags(android.content.Intent.FLAG_ACTIVITY_NEW_TASK)
                    result.success(
                        try {
                            startActivity(open)
                            true
                        } catch (_: android.content.ActivityNotFoundException) {
                            false
                        },
                    )
                }
                else -> result.notImplemented()
            }
        }
    }
}
