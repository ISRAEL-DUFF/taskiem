package app.taskiem.taskiem

import android.annotation.SuppressLint
import android.app.Notification
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.BitmapShader
import android.graphics.Canvas
import android.graphics.Matrix
import android.graphics.Paint
import android.graphics.Shader
import android.graphics.Typeface
import android.os.Bundle
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.app.Person
import androidx.core.app.RemoteInput
import androidx.core.content.ContextCompat
import androidx.core.content.pm.ShortcutInfoCompat
import androidx.core.content.pm.ShortcutManagerCompat
import androidx.core.graphics.drawable.IconCompat
import org.json.JSONArray
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL
import java.util.UUID

// How a notification looks on Android (docs/spec/chat-push.md, "What a phone
// shows"). The server sends the words and what to draw beside them
// (engine/push/look.go); the app draws them here: who it is from as a round
// picture, a chat's messages together with Reply and Mark as read, money as
// the amount and a line icon, and buttons that open the right page. Nothing
// is paid, approved or accepted from here.
object Notes {
    /**
     * What a notification was drawn from, kept in it to draw it again; not
     * what lets it answer, which other apps that read notifications would see.
     */
    private const val DATA = "taskiem_note"

    /** What a press carries to the app (MainActivity) or to [NoteActions]. */
    const val OPEN = "app.taskiem.taskiem.OPEN_NOTE"
    const val TAG = "note_tag"
    const val LINK = "note_link"
    const val BUSINESS = "note_business"
    const val NOTE = "note_data"
    const val REPLY_ID = "note_reply_id"
    const val TEXT = "note_text"

    /** Draws what the server sent; [quiet]: again, without a sound. */
    @SuppressLint("MissingPermission") // notify is skipped without it
    fun draw(context: Context, data: Map<String, String>, quiet: Boolean = false) {
        val manager = NotificationManagerCompat.from(context)
        if (!manager.areNotificationsEnabled()) return
        val title = data["title"].orEmpty().ifEmpty { "Taskiem" }
        val body = data["body"].orEmpty()
        val more = data["more"].orEmpty()
        val tag = data["tag"].orEmpty().ifEmpty { "taskiem" }
        val lines = linesOf(data)
        val face = face(context, data)
        val at = lines.lastOrNull()?.at ?: System.currentTimeMillis()

        val n = NotificationCompat.Builder(context, channelOf(data))
            .setSmallIcon(R.drawable.ic_notification)
            .setColor(ContextCompat.getColor(context, R.color.notification))
            .setContentTitle(title)
            .setContentText(listOf(body, more).filter { it.isNotEmpty() }.joinToString(" · "))
            .setLargeIcon(face)
            .setWhen(at)
            .setShowWhen(true)
            .setAutoCancel(true)
            .setSilent(quiet)
            .setOnlyAlertOnce(quiet)
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setNumber(data["unread"]?.toIntOrNull() ?: 0)
            .setContentIntent(opens(context, data, data["link"].orEmpty(), tag))
            .addExtras(Bundle().apply { putString(DATA, JSONObject(data - "act").toString()) })
        data["in"]?.let { n.setSubText(it) }

        if (lines.isNotEmpty()) {
            chat(context, n, data, title, tag, lines, face)
        } else {
            n.setStyle(NotificationCompat.BigTextStyle().bigText(listOf(body, more).filter { it.isNotEmpty() }.joinToString("\n")))
            n.setCategory(if (data["sign"] == "lock") NotificationCompat.CATEGORY_STATUS else NotificationCompat.CATEGORY_EVENT)
        }
        for (o in objects(data["buttons"])) {
            val label = o.optString("label")
            val link = o.optString("link")
            if (label.isEmpty()) continue
            // One with no page only takes the notification away ("It was me").
            val press = if (link.isEmpty()) tells(context, NoteActions.DONE, data, tag) else opens(context, data, link, tag)
            n.addAction(NotificationCompat.Action.Builder(0, label, press).build())
        }
        try {
            manager.notify(tag, 0, n.build())
        } catch (_: SecurityException) {
            // Turned off meanwhile.
        }
    }

    /** One message of a chat; [mine]: a reply sent from the notification. */
    private class Line(val from: String, val text: String, val at: Long, val mine: Boolean)

    private fun objects(raw: String?): List<JSONObject> = try {
        val a = JSONArray(raw ?: "[]")
        (0 until a.length()).mapNotNull { a.optJSONObject(it) }
    } catch (_: org.json.JSONException) {
        emptyList()
    }

    private fun linesOf(data: Map<String, String>) =
        objects(data["lines"]).map { Line(it.optString("from"), it.optString("text"), it.optLong("at"), it.optBoolean("mine")) }

    // A chat: its messages, who wrote each in a group or a business's chat,
    // and the two answers that need no opening. With a shortcut of its own
    // Android 11 and later shows it among the conversations, its picture
    // first and Taskiem's mark on it.
    private fun chat(context: Context, n: NotificationCompat.Builder, data: Map<String, String>, title: String, tag: String, lines: List<Line>, face: Bitmap?) {
        val me = Person.Builder().setName("You").setKey("me").build()
        val icon = face?.let { IconCompat.createWithBitmap(it) }
        val one = Person.Builder().setName(title).setKey(tag).setIcon(icon).build()
        val several = data["group"] == "1" || lines.any { it.from.isNotEmpty() }
        val style = NotificationCompat.MessagingStyle(me).setGroupConversation(several)
        if (several) style.setConversationTitle(title)
        for (l in lines) {
            val who = when {
                l.mine -> null // the person's own
                l.from.isEmpty() -> one
                else -> Person.Builder().setName(l.from).setKey(l.from).setIcon(IconCompat.createWithBitmap(letters(context, l.from))).build()
            }
            style.addMessage(l.text, l.at, who)
        }
        n.setStyle(style).setCategory(NotificationCompat.CATEGORY_MESSAGE)
        try {
            val s = ShortcutInfoCompat.Builder(context, tag)
                .setShortLabel(title)
                .setLongLived(true)
                .setPerson(one)
                .setIntent(openIntent(context, data["link"].orEmpty(), data["business"], tag))
            if (face != null) s.setIcon(IconCompat.createWithAdaptiveBitmap(padded(face)))
            ShortcutManagerCompat.pushDynamicShortcut(context, s.build())
            n.setShortcutId(tag)
        } catch (_: Exception) {
            // Without one it is still drawn, among the others.
        }
        if (data["act"].isNullOrEmpty()) return
        // An answer from a locked phone needs it unlocked first (Android 12
        // and later): anyone may be holding it.
        n.addAction(
            NotificationCompat.Action.Builder(0, "Reply", tells(context, NoteActions.REPLY, data, tag, typed = true))
                .addRemoteInput(RemoteInput.Builder(TEXT).setLabel("Reply").build())
                .setSemanticAction(NotificationCompat.Action.SEMANTIC_ACTION_REPLY)
                .setShowsUserInterface(false)
                .setAuthenticationRequired(true)
                .setAllowGeneratedReplies(false)
                .build(),
        )
        n.addAction(
            NotificationCompat.Action.Builder(0, "Mark as read", tells(context, NoteActions.READ, data, tag))
                .setSemanticAction(NotificationCompat.Action.SEMANTIC_ACTION_MARK_AS_READ)
                .setShowsUserInterface(false)
                .setAuthenticationRequired(true)
                .build(),
        )
    }

    // --- what a press does ---

    private fun openIntent(context: Context, link: String, business: String?, tag: String) =
        Intent(context, MainActivity::class.java)
            .setAction(OPEN)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP)
            .putExtra(LINK, link)
            .putExtra(BUSINESS, business.orEmpty())
            .putExtra(TAG, tag)

    private fun opens(context: Context, data: Map<String, String>, link: String, tag: String): PendingIntent =
        PendingIntent.getActivity(
            context,
            "$tag $link".hashCode(),
            openIntent(context, link, data["business"], tag),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )

    private fun tells(context: Context, what: String, data: Map<String, String>, tag: String, typed: Boolean = false): PendingIntent {
        val i = Intent(context, NoteActions::class.java).setAction(what).putExtra(TAG, tag).putExtra(NOTE, JSONObject(data).toString())
        // What was typed is put in the intent by Android, so it must be able to.
        val may = if (typed && android.os.Build.VERSION.SDK_INT >= 31) PendingIntent.FLAG_MUTABLE else if (typed) 0 else PendingIntent.FLAG_IMMUTABLE
        return PendingIntent.getBroadcast(context, tag.hashCode(), i, PendingIntent.FLAG_UPDATE_CURRENT or may)
    }

    // --- after an answer ---

    /** The data [tag]'s notification shows now, else what the press came with. */
    private fun shown(context: Context, tag: String, pressed: String?): Map<String, String>? {
        val manager = context.getSystemService(NotificationManager::class.java)
        val now = manager?.activeNotifications?.firstOrNull { it.tag == tag }?.notification?.extras?.getString(DATA)
        val came = dataOf(pressed) ?: return dataOf(now)
        return (dataOf(now) ?: return came) + ("act" to came["act"].orEmpty())
    }

    fun dataOf(raw: String?): Map<String, String>? = try {
        raw?.let { r -> JSONObject(r).let { o -> o.keys().asSequence().associateWith { o.getString(it) } } }
    } catch (_: org.json.JSONException) {
        null
    }

    /** The reply was sent: it stands under the messages it answers. */
    fun replied(context: Context, tag: String, pressed: String?, text: String) {
        cancel(context, "$tag:reply")
        val data = shown(context, tag, pressed) ?: return
        val lines = JSONArray(objects(data["lines"]))
        lines.put(JSONObject().put("text", text).put("at", System.currentTimeMillis()).put("mine", true))
        draw(context, data + ("lines" to lines.toString()), quiet = true)
    }

    /** As it was, its "sending" ended. */
    fun again(context: Context, tag: String, pressed: String?) {
        shown(context, tag, pressed)?.let { draw(context, it, quiet = true) }
    }

    /**
     * A reply that was not sent, never lost: its words, why, and Try again
     * when trying can help (the same [id], so it is never said twice).
     */
    @SuppressLint("MissingPermission")
    fun notSent(context: Context, tag: String, pressed: String?, text: String, why: String, id: String, retry: Boolean) {
        again(context, tag, pressed)
        val data = dataOf(pressed) ?: return
        val n = NotificationCompat.Builder(context, channelOf(data))
            .setSmallIcon(R.drawable.ic_notification)
            .setColor(ContextCompat.getColor(context, R.color.notification))
            .setLargeIcon(sign(context, "not_sent"))
            .setContentTitle("Your reply was not sent")
            .setContentText(text)
            .setStyle(NotificationCompat.BigTextStyle().bigText("$text\n$why"))
            .setAutoCancel(true)
            .setCategory(NotificationCompat.CATEGORY_ERROR)
            .setContentIntent(opens(context, data, data["link"].orEmpty(), "$tag:reply"))
        data["in"]?.let { n.setSubText(it) }
        if (retry) {
            val i = Intent(context, NoteActions::class.java).setAction(NoteActions.REPLY)
                .putExtra(TAG, tag).putExtra(NOTE, pressed).putExtra(REPLY_ID, id).putExtra(TEXT, text)
            val press = PendingIntent.getBroadcast(context, "$tag:reply".hashCode(), i, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
            n.addAction(NotificationCompat.Action.Builder(0, "Try again", press).setAuthenticationRequired(true).build())
        }
        try {
            NotificationManagerCompat.from(context).notify("$tag:reply", 0, n.build())
        } catch (_: SecurityException) {
            // Turned off meanwhile.
        }
    }

    fun cancel(context: Context, tag: String) = NotificationManagerCompat.from(context).cancel(tag, 0)

    /** Signing out: nothing this person was shown stays, nor their chats' names on the app's icon. */
    fun clear(context: Context) {
        NotificationManagerCompat.from(context).cancelAll()
        try {
            val ids = ShortcutManagerCompat.getShortcuts(
                context,
                ShortcutManagerCompat.FLAG_MATCH_DYNAMIC or ShortcutManagerCompat.FLAG_MATCH_CACHED,
            ).map { it.id }
            ShortcutManagerCompat.removeAllDynamicShortcuts(context)
            ShortcutManagerCompat.removeLongLivedShortcuts(context, ids)
        } catch (_: Exception) {
            // Left: a tap on one opens nothing of theirs.
        }
    }

    // --- the channel ---

    // Money and sign-ins are quieted apart from chats: one who turns the
    // sound of chats off still hears of a payment that failed.
    private fun channelOf(data: Map<String, String>): String {
        val kind = data["kind"].orEmpty().ifEmpty { "business" }
        if (kind != "you") return kind
        return when (data["sign"]) {
            "in", "out", "not_sent" -> "money"
            // A change to the account, or to their work in a business.
            "lock", "people" -> "security"
            else -> kind
        }
    }

    // --- the picture ---

    private const val SIZE = 192

    // Whose it is: their picture, else their letters; else the line icon of
    // what it is about.
    private fun face(context: Context, data: Map<String, String>): Bitmap? {
        val who = data["who"].orEmpty()
        picture(context, data["face"].orEmpty())?.let { return round(it) }
        if (who.isNotEmpty()) return letters(context, who)
        return sign(context, data["sign"].orEmpty())
    }

    // The picture's address is the server's own, good for this person for a
    // while; without it in a few seconds the letters stand in.
    private fun picture(context: Context, path: String): Bitmap? {
        if (!path.startsWith("/v1/push/face/")) return null
        val base = TaskiemApplication.server(context) ?: return null
        return try {
            val c = URL(base + path).openConnection() as HttpURLConnection
            c.connectTimeout = 3000
            c.readTimeout = 3000
            c.instanceFollowRedirects = false
            try {
                if (c.responseCode != 200) return null
                val bytes = c.inputStream.use { it.readUpTo(1024 * 1024) } ?: return null
                val size = BitmapFactory.Options().apply { inJustDecodeBounds = true }
                BitmapFactory.decodeByteArray(bytes, 0, bytes.size, size)
                if (size.outWidth <= 0 || size.outHeight <= 0) return null
                var by = 1
                while (minOf(size.outWidth, size.outHeight) / (by * 2) >= SIZE) by *= 2
                BitmapFactory.decodeByteArray(bytes, 0, bytes.size, BitmapFactory.Options().apply { inSampleSize = by })
            } finally {
                c.disconnect()
            }
        } catch (_: Exception) {
            null
        }
    }

    private fun java.io.InputStream.readUpTo(max: Int): ByteArray? {
        val out = java.io.ByteArrayOutputStream()
        val buf = ByteArray(16384)
        while (true) {
            val n = read(buf)
            if (n < 0) return out.toByteArray()
            if (out.size() + n > max) return null
            out.write(buf, 0, n)
        }
    }

    private fun canvas(draw: (Canvas) -> Unit): Bitmap =
        Bitmap.createBitmap(SIZE, SIZE, Bitmap.Config.ARGB_8888).also { draw(Canvas(it)) }

    private fun round(from: Bitmap) = canvas { c ->
        val side = minOf(from.width, from.height)
        val shader = BitmapShader(from, Shader.TileMode.CLAMP, Shader.TileMode.CLAMP)
        shader.setLocalMatrix(
            Matrix().apply {
                setTranslate(-(from.width - side) / 2f, -(from.height - side) / 2f)
                postScale(SIZE / side.toFloat(), SIZE / side.toFloat())
            },
        )
        c.drawCircle(SIZE / 2f, SIZE / 2f, SIZE / 2f, Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG).apply { this.shader = shader })
    }

    // An adaptive icon shows its middle two thirds: the picture there, on
    // its own colour.
    private fun padded(face: Bitmap): Bitmap {
        val all = SIZE * 3 / 2
        val out = Bitmap.createBitmap(all, all, Bitmap.Config.ARGB_8888)
        val c = Canvas(out)
        c.drawColor(face.getPixel(SIZE / 2, 2) or (0xFF shl 24))
        c.drawBitmap(face, (all - SIZE) / 2f, (all - SIZE) / 2f, null)
        return out
    }

    // As the app's own faces (lib/theme/look.dart tkFaceTints, lib/kit/look.dart
    // tkFaceTint, lib/chat/words.dart initialsOf): a person keeps their colour.
    private val LIGHT = listOf(
        0xFFCBF2EF to 0xFF046961, 0xFFFEE2D7 to 0xFFC3522A, 0xFFF4DED1 to 0xFF835436,
        0xFFDBE9FB to 0xFF2A5B9C, 0xFFE9E0FB to 0xFF5B3FA3, 0xFFDCF5D6 to 0xFF2E6B2A,
    )
    private val DARK = listOf(
        0xFF0F3B38 to 0xFF7FDAD0, 0xFF4A2A1F to 0xFFFFB59A, 0xFF3F3025 to 0xFFE3B896,
        0xFF1D3150 to 0xFFA8C7F5, 0xFF2F2650 to 0xFFC9B6F7, 0xFF203A1F to 0xFFA7E29D,
    )

    private fun dark(context: Context) =
        (context.resources.configuration.uiMode and android.content.res.Configuration.UI_MODE_NIGHT_MASK) == android.content.res.Configuration.UI_MODE_NIGHT_YES

    private fun initials(name: String): String {
        fun first(w: String) = String(Character.toChars(w.codePointAt(0))).uppercase()
        val words = name.split(Regex("\\s+")).filter { it.isNotEmpty() && Character.isLetter(it.codePointAt(0)) }
        return if (words.isNotEmpty()) words.take(2).joinToString("") { first(it) } else if (name.isEmpty()) "" else first(name)
    }

    private fun letters(context: Context, name: String): Bitmap {
        var h = 0
        for (c in name.trim().lowercase()) h = (h * 31 + c.code) and 0x7fffffff
        val tints = if (dark(context)) DARK else LIGHT
        val (ground, ink) = tints[h % tints.size]
        return canvas { c ->
            c.drawCircle(SIZE / 2f, SIZE / 2f, SIZE / 2f, Paint(Paint.ANTI_ALIAS_FLAG).apply { color = ground.toInt() })
            val p = Paint(Paint.ANTI_ALIAS_FLAG).apply {
                color = ink.toInt()
                textSize = SIZE * 0.38f
                textAlign = Paint.Align.CENTER
                typeface = Typeface.create("sans-serif-medium", Typeface.NORMAL)
            }
            c.drawText(initials(name.trim()), SIZE / 2f, SIZE / 2f - (p.ascent() + p.descent()) / 2, p)
        }
    }

    private fun sign(context: Context, name: String): Bitmap? {
        val id = when (name) {
            "in" -> R.drawable.sign_in
            "out" -> R.drawable.sign_out
            "not_sent" -> R.drawable.sign_not_sent
            "approve" -> R.drawable.sign_approve
            "lock" -> R.drawable.sign_lock
            "order" -> R.drawable.sign_order
            "bill" -> R.drawable.sign_bill
            "customer" -> R.drawable.sign_customer
            "calendar" -> R.drawable.sign_calendar
            "star" -> R.drawable.sign_star
            "slip" -> R.drawable.sign_slip
            "people" -> R.drawable.sign_people
            "card" -> R.drawable.sign_card
            "bars" -> R.drawable.sign_bars
            "clock" -> R.drawable.sign_clock
            else -> return null
        }
        val icon = ContextCompat.getDrawable(context, id)?.mutate() ?: return null
        return canvas { c ->
            c.drawCircle(SIZE / 2f, SIZE / 2f, SIZE / 2f, Paint(Paint.ANTI_ALIAS_FLAG).apply { color = ContextCompat.getColor(context, R.color.sign_ground) })
            icon.setTint(ContextCompat.getColor(context, R.color.sign_ink))
            val at = SIZE / 4
            icon.setBounds(at, at, SIZE - at, SIZE - at)
            icon.draw(c)
        }
    }

    fun newId(): String = UUID.randomUUID().toString()
}
