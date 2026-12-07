package com.github.wuyunyoujiduo_jpg.mindmap.internal.sharein

import android.app.Activity
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.provider.OpenableColumns
import dev.mygo.Native
import org.json.JSONArray
import org.json.JSONObject
import java.io.File

// What other apps share to MyMind: ShareActivity, which the share sheet
// lists (AndroidManifest.xml), copies the files it is given into the
// app's folder, writes what it was given at the end of a queue there and
// brings the app forward; Take hands the queue to Go and empties it. The
// queue is a file, so that what is shared while the app is not running
// waits for it.

fun makeInbox(): Inbox {
    Shortcuts.set(Native.context)
    return QueueInbox()
}

// The app's icon held on the home screen lists what is done most away
// from a computer (0.115): 记一条, 说一条 and 今天, each a mymind://
// address the app opens (share.go's openURL). Set as the app starts, as
// Android keeps them; a launcher that has none ignores them.
internal object Shortcuts {
    private val all = listOf(
        Triple("note", "记一条", "记一条随记或任务"),
        Triple("voice", "说一条", "说一句，记成随记"),
        Triple("today", "今天", "看今天的任务"),
    )

    fun set(ctx: Context) {
        if (Build.VERSION.SDK_INT < 25) return
        try {
            val sm = ctx.getSystemService(android.content.pm.ShortcutManager::class.java) ?: return
            val launch = ctx.packageManager.getLaunchIntentForPackage(ctx.packageName)?.component ?: return
            val icon = android.graphics.drawable.Icon.createWithResource(ctx, ctx.applicationInfo.icon)
            val list = all.mapIndexed { i, (id, short, long) ->
                val open = Intent(Intent.ACTION_VIEW, Uri.parse("mymind://$id"))
                    .setComponent(launch)
                    .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP)
                android.content.pm.ShortcutInfo.Builder(ctx, id)
                    .setShortLabel(short)
                    .setLongLabel(long)
                    .setIcon(icon)
                    .setRank(i)
                    .setIntent(open)
                    .build()
            }
            sm.dynamicShortcuts = list
        } catch (e: Exception) {
            // No shortcuts: the app works as before.
        }
    }
}

private class QueueInbox : Inbox {
    override fun take(): List<Shared> = Queue.take(Native.context)
}

internal object Queue {
    private fun dir(ctx: Context) = File(ctx.filesDir, "sharein").apply { mkdirs() }
    private fun file(ctx: Context) = File(dir(ctx), "queue.json")

    @Synchronized
    fun add(ctx: Context, s: Shared) {
        val all = read(ctx)
        all.put(JSONObject().put("text", s.text).put("subject", s.subject).put("files", JSONArray(s.files)))
        file(ctx).writeText(all.toString())
    }

    @Synchronized
    fun take(ctx: Context): List<Shared> {
        val all = read(ctx)
        file(ctx).delete()
        return (0 until all.length()).map { i ->
            val o = all.getJSONObject(i)
            val fs = o.optJSONArray("files") ?: JSONArray()
            Shared(o.optString("text"), o.optString("subject"), (0 until fs.length()).map { fs.getString(it) })
        }
    }

    private fun read(ctx: Context): JSONArray = try {
        JSONArray(file(ctx).readText())
    } catch (e: Exception) {
        JSONArray()
    }

    // A file of the folder for what uri holds, by the name the other app
    // gave it; null when it cannot be read.
    fun copy(ctx: Context, uri: Uri): String? {
        try {
            return copyIn(ctx, uri)
        } catch (e: Exception) {
            return null
        }
    }

    private fun copyIn(ctx: Context, uri: Uri): String? {
        var name = "分享"
        ctx.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { c ->
            if (c.moveToFirst() && !c.isNull(0)) name = c.getString(0)
        }
        name = name.replace('/', '_').ifBlank { "分享" }
        val into = File(dir(ctx), System.nanoTime().toString()).apply { mkdirs() }
        val out = File(into, name)
        val input = ctx.contentResolver.openInputStream(uri) ?: return null
        input.use { i -> out.outputStream().use { i.copyTo(it) } }
        return out.path
    }
}

class ShareActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val i = intent
        val text = i.getStringExtra(Intent.EXTRA_TEXT) ?: i.getCharSequenceExtra(Intent.EXTRA_TEXT)?.toString() ?: ""
        val subject = i.getStringExtra(Intent.EXTRA_SUBJECT) ?: i.getStringExtra(Intent.EXTRA_TITLE) ?: ""
        val uris = mutableListOf<Uri>()
        when (i.action) {
            Intent.ACTION_SEND -> stream(i)?.let { uris.add(it) }
            Intent.ACTION_SEND_MULTIPLE -> uris.addAll(streams(i))
        }
        val files = uris.mapNotNull { Queue.copy(this, it) }
        if (text.isNotBlank() || files.isNotEmpty()) {
            Queue.add(this, Shared(text, subject, files))
        }
        packageManager.getLaunchIntentForPackage(packageName)?.let {
            it.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_RESET_TASK_IF_NEEDED)
            startActivity(it)
        }
        finish()
    }

    @Suppress("DEPRECATION")
    private fun stream(i: Intent): Uri? =
        if (Build.VERSION.SDK_INT >= 33) i.getParcelableExtra(Intent.EXTRA_STREAM, Uri::class.java)
        else i.getParcelableExtra(Intent.EXTRA_STREAM) as? Uri

    @Suppress("DEPRECATION")
    private fun streams(i: Intent): List<Uri> =
        (if (Build.VERSION.SDK_INT >= 33) i.getParcelableArrayListExtra(Intent.EXTRA_STREAM, Uri::class.java)
        else i.getParcelableArrayListExtra<Uri>(Intent.EXTRA_STREAM)) ?: emptyList()
}
