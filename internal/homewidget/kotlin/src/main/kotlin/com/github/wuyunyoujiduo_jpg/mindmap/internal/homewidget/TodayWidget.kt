package com.github.wuyunyoujiduo_jpg.mindmap.internal.homewidget

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.widget.RemoteViews

// TodayWidget is MyMind's widget on the home screen: today's tasks as the
// app last gave them (Board.show), a tap opening 今天 (mymind://today)
// and its ＋ 记一条 (mymind://note), the addresses the icon's shortcuts
// open. The system asks it to draw when it is placed and as the home
// screen starts; the app draws it anew as today's tasks change.
class TodayWidget : AppWidgetProvider() {
    override fun onUpdate(context: Context, manager: AppWidgetManager, ids: IntArray) {
        for (id in ids) {
            manager.updateAppWidget(id, views(context))
        }
    }

    companion object {
        private const val KEPT = "mymind_home_widget"

        fun keep(ctx: Context, head: String, body: String) {
            ctx.getSharedPreferences(KEPT, Context.MODE_PRIVATE).edit()
                .putString("head", head)
                .putString("body", body)
                .apply()
        }

        fun drawAll(ctx: Context) {
            val manager = AppWidgetManager.getInstance(ctx) ?: return
            val ids = manager.getAppWidgetIds(ComponentName(ctx, TodayWidget::class.java))
            for (id in ids) {
                manager.updateAppWidget(id, views(ctx))
            }
        }

        private fun views(ctx: Context): RemoteViews {
            val kept = ctx.getSharedPreferences(KEPT, Context.MODE_PRIVATE)
            val v = RemoteViews(ctx.packageName, R.layout.mymind_today_widget)
            v.setTextViewText(R.id.mymind_widget_head, kept.getString("head", null) ?: "今天")
            v.setTextViewText(R.id.mymind_widget_body, kept.getString("body", null) ?: "打开 MyMind，这里就是今天要做的事")
            v.setOnClickPendingIntent(R.id.mymind_widget_root, open(ctx, "mymind://today", 1))
            v.setOnClickPendingIntent(R.id.mymind_widget_add, open(ctx, "mymind://note", 2))
            return v
        }

        private fun open(ctx: Context, address: String, code: Int): PendingIntent {
            val i = Intent(Intent.ACTION_VIEW, Uri.parse(address))
                .setPackage(ctx.packageName)
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            return PendingIntent.getActivity(ctx, code, i, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
        }
    }
}
