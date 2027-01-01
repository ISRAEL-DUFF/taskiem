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
    // from WhatsApp), kept as its address until the app takes it; read then,
    // off the main thread (a sheet from Drive can come over the network).
    // Up to 2 MB, the server's limit: a larger file is refused whole, never
    // passed on cut short.
    private var shared: Intent? = null
    private var sharedChannel: MethodChannel? = null
    private val maxShared = 2 * 1024 * 1024

    private fun keepShared(intent: Intent?): Boolean {
        if (intent?.action != Intent.ACTION_SEND) return false
        @Suppress("DEPRECATION")
        intent.getParcelableExtra<Uri>(Intent.EXTRA_STREAM) ?: return false
        shared = intent
        return true
    }

    // The file's name (with an extension from its type when it has none),
    // its type and its bytes; or too_big; or null when it can't be read.
    private fun readShared(intent: Intent): Map<String, Any>? {
        @Suppress("DEPRECATION")
        val uri = intent.getParcelableExtra<Uri>(Intent.EXTRA_STREAM) ?: return null
        val type = intent.type ?: contentResolver.getType(uri) ?: ""
        var name = ""
        return try {
            contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { c ->
                if (c.moveToFirst()) name = c.getString(0) ?: ""
            }
            if (name.isBlank()) name = uri.lastPathSegment?.substringAfterLast('/') ?: "sheet"
            if (!name.contains('.')) {
                name += when {
                    type.contains("csv") || type.contains("comma-separated") -> ".csv"
                    type.contains("spreadsheetml") || type.contains("excel") -> ".xlsx"
                    else -> ""
                }
            }
            val out = java.io.ByteArrayOutputStream()
            var tooBig = false
            contentResolver.openInputStream(uri)?.use { s ->
                val buf = ByteArray(16384)
                while (true) {
                    val n = s.read(buf)
                    if (n < 0) break
                    if (out.size() + n > maxShared) {
                        tooBig = true
                        break
                    }
                    out.write(buf, 0, n)
                }
            } ?: return null
            if (tooBig) mapOf("name" to name, "type" to type, "too_big" to true)
            else mapOf("name" to name, "type" to type, "bytes" to out.toByteArray())
        } catch (_: Exception) {
            null
        }
    }

    // lib/app/notify_firebase.dart: a tap on a notification the app drew
    // (Notes.kt), or on one of its buttons, kept until the app takes it.
    private var tapped: Map<String, String>? = null
    private var notifyChannel: MethodChannel? = null

    private fun keepTapped(intent: Intent?): Boolean {
        if (intent?.action != Notes.OPEN) return false
        val link = intent.getStringExtra(Notes.LINK) ?: return false
        // A button does not take its notification away by itself.
        intent.getStringExtra(Notes.TAG)?.let { Notes.cancel(applicationContext, it) }
        tapped = mapOf("link" to link, "business" to intent.getStringExtra(Notes.BUSINESS).orEmpty())
        return true
    }

    override fun onCreate(savedInstanceState: android.os.Bundle?) {
        super.onCreate(savedInstanceState)
        // Not again when Android brings the app back after closing it, or
        // when it is opened from Recents with the share it started with.
        val fromHistory = ((intent?.flags ?: 0) and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY) != 0
        if (savedInstanceState == null && !fromHistory) {
            keepShared(intent)
            keepTapped(intent)
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        if (keepShared(intent)) sharedChannel?.invokeMethod("arrived", null)
        if (keepTapped(intent)) notifyChannel?.invokeMethod("tapped", null)
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        sharedChannel = MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "taskiem/shared").also {
            it.setMethodCallHandler { call, result ->
                when (call.method) {
                    "take" -> {
                        val i = shared
                        shared = null
                        if (i == null) {
                            result.success(null)
                        } else {
                            Thread {
                                val x = readShared(i)
                                runOnUiThread { result.success(x) }
                            }.start()
                        }
                    }
                    else -> result.notImplemented()
                }
            }
        }
        // lib/app/notify.dart: the server's Firebase values, kept for when the
        // phone starts the app for a notification (TaskiemApplication).
        val notify = MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "taskiem/notify")
        notifyChannel = notify
        notify.setMethodCallHandler { call, result ->
            when (call.method) {
                "keep" -> {
                    @Suppress("UNCHECKED_CAST")
                    TaskiemApplication.keep(applicationContext, call.arguments as? Map<String, String>)
                    result.success(null)
                }
                "clear" -> {
                    // Signing out: what this person was shown leaves the tray.
                    Notes.clear(applicationContext)
                    result.success(null)
                }
                "seen" -> {
                    // Its chat is open: read there.
                    (call.arguments as? String)?.let { tag -> Notes.cancel(applicationContext, tag) }
                    result.success(null)
                }
                "take" -> {
                    result.success(tapped)
                    tapped = null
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
