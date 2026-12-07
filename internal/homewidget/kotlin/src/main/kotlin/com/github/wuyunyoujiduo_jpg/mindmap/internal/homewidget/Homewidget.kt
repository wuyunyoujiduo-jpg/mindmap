package com.github.wuyunyoujiduo_jpg.mindmap.internal.homewidget

import dev.mygo.Native

// The board of the widgets on the home screen: what the app gives is kept
// (TodayWidget.keep), for the system draws a widget when the app is not
// running, and the widgets placed are drawn anew with it.

fun makeBoard(): Board = AndroidBoard()

private class AndroidBoard : Board {
    override fun show(head: String, body: String) {
        val ctx = Native.context
        TodayWidget.keep(ctx, head, body)
        TodayWidget.drawAll(ctx)
    }
}
