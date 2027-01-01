package app.taskiem.taskiem

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import androidx.core.app.RemoteInput
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL

// A notification's own answers (Notes.kt): Reply and Mark as read, told to
// the server with the token the notification came with (POST /v1/push/act),
// without opening the app; and a button that only takes it away.
class NoteActions : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val app = context.applicationContext
        val tag = intent.getStringExtra(Notes.TAG) ?: return
        val note = intent.getStringExtra(Notes.NOTE)
        val token = Notes.dataOf(note)?.get("act")
        when (intent.action) {
            DONE -> Notes.cancel(app, tag)
            READ -> {
                Notes.cancel(app, tag)
                if (token.isNullOrEmpty()) return
                later { if (tell(app, JSONObject().put("token", token).put("do", "read")).retry) Notes.again(app, tag, note) }
            }
            REPLY -> {
                val typed = RemoteInput.getResultsFromIntent(intent)?.getCharSequence(Notes.TEXT)?.toString() ?: intent.getStringExtra(Notes.TEXT)
                val text = typed.orEmpty().trim()
                if (text.isEmpty() || token.isNullOrEmpty()) return Notes.again(app, tag, note)
                val id = intent.getStringExtra(Notes.REPLY_ID) ?: Notes.newId()
                later {
                    val said = tell(app, JSONObject().put("token", token).put("do", "reply").put("text", text).put("id", id))
                    if (said.ok) Notes.replied(app, tag, note, text) else Notes.notSent(app, tag, note, text, said.why, id, said.retry)
                }
            }
        }
    }

    private class Said(val ok: Boolean, val why: String = "", val retry: Boolean = false)

    // Off the main thread, the receiver kept alive until it is done.
    private fun later(work: () -> Unit) {
        val pending = goAsync()
        Thread {
            try {
                work()
            } finally {
                pending.finish()
            }
        }.start()
    }

    private fun tell(context: Context, body: JSONObject): Said {
        val base = TaskiemApplication.server(context) ?: return Said(false, "Open Taskiem to send it.")
        return try {
            val c = URL("$base/v1/push/act").openConnection() as HttpURLConnection
            try {
                c.requestMethod = "POST"
                c.connectTimeout = 4000
                c.readTimeout = 5000
                c.instanceFollowRedirects = false
                c.doOutput = true
                c.setRequestProperty("Content-Type", "application/json")
                c.outputStream.use { it.write(body.toString().toByteArray()) }
                val status = c.responseCode
                if (status in 200..299) return Said(true)
                val words = try {
                    c.errorStream?.bufferedReader()?.use { JSONObject(it.readText()).optString("error") }
                } catch (_: Exception) {
                    null
                }
                val retry = status == 429 || status >= 500
                Said(false, if (retry || words.isNullOrEmpty()) "Try again in a moment." else words, retry)
            } finally {
                c.disconnect()
            }
        } catch (_: java.io.IOException) {
            Said(false, "You’re offline. Try again when you’re back online.", retry = true)
        }
    }

    companion object {
        const val REPLY = "app.taskiem.taskiem.NOTE_REPLY"
        const val READ = "app.taskiem.taskiem.NOTE_READ"
        const val DONE = "app.taskiem.taskiem.NOTE_DONE"
    }
}
