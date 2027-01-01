package app.taskiem.taskiem

import android.app.ActivityManager
import android.app.KeyguardManager
import android.content.Context
import com.google.firebase.messaging.RemoteMessage
import io.flutter.plugins.firebase.messaging.FlutterFirebaseMessagingService

// A notification came. One with words of its own Android has shown already
// (a server from before the app drew them, or words hidden on an older
// app); one that is data alone is drawn here (Notes.kt), unless the app is
// in front, where the app itself shows it (lib/app/notify.dart).
class TaskiemMessaging : FlutterFirebaseMessagingService() {
    override fun onMessageReceived(remoteMessage: RemoteMessage) {
        super.onMessageReceived(remoteMessage)
        val data = remoteMessage.data
        if (remoteMessage.notification != null || data["title"].isNullOrEmpty() || inFront(this)) return
        Notes.draw(this, data)
    }

    companion object {
        // As the plugin decides whether the app is told (its
        // FlutterFirebaseMessagingUtils), so one of the two shows it.
        fun inFront(context: Context): Boolean {
            if (context.getSystemService(KeyguardManager::class.java)?.isKeyguardLocked == true) return false
            val all = context.getSystemService(ActivityManager::class.java)?.runningAppProcesses ?: return false
            return all.any { it.importance == ActivityManager.RunningAppProcessInfo.IMPORTANCE_FOREGROUND && it.processName == context.packageName }
        }
    }
}
