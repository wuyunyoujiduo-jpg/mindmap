package com.github.wuyunyoujiduo_jpg.mindmap.internal.syscal

import android.Manifest
import android.content.ContentUris
import android.content.pm.PackageManager
import android.provider.CalendarContract
import dev.mygo.Native
import java.time.Instant
import java.time.ZoneId
import java.time.ZoneOffset

// The phone's calendars, read from the calendar provider's instances (an
// event that repeats is one a time). READ_CALENDAR (mygo.json) is asked for
// from the activity; its answer comes to the activity, MyGo's, so Access
// looks until it is given, a minute at most, on the calling thread, a
// goroutine's. An event of the whole day is kept by the provider in UTC:
// its dates are made the phone's local midnights.

fun makeCalendars(): Calendars = ProviderCalendars()

private class ProviderCalendars : Calendars {
    private fun allowed() =
        Native.context.checkSelfPermission(Manifest.permission.READ_CALENDAR) == PackageManager.PERMISSION_GRANTED

    override fun access(ask: Boolean): Boolean {
        if (allowed()) return true
        if (!ask) return false
        val act = Native.activity ?: return false
        act.runOnUiThread { act.requestPermissions(arrayOf(Manifest.permission.READ_CALENDAR), 7302) }
        var waited = 0
        while (!allowed() && waited < 60_000) {
            Thread.sleep(300)
            waited += 300
        }
        return allowed()
    }

    override fun events(from: Instant, to: Instant): List<Event> {
        if (!allowed()) return emptyList()
        val uri = CalendarContract.Instances.CONTENT_URI.buildUpon().also {
            ContentUris.appendId(it, from.toEpochMilli())
            ContentUris.appendId(it, to.toEpochMilli())
        }.build()
        val cols = arrayOf(
            CalendarContract.Instances.EVENT_ID,
            CalendarContract.Instances.TITLE,
            CalendarContract.Instances.BEGIN,
            CalendarContract.Instances.END,
            CalendarContract.Instances.ALL_DAY,
            CalendarContract.Instances.CALENDAR_DISPLAY_NAME,
            CalendarContract.Instances.DISPLAY_COLOR,
            CalendarContract.Instances.EVENT_LOCATION,
        )
        val out = mutableListOf<Event>()
        val zone = ZoneId.systemDefault()
        Native.context.contentResolver.query(uri, cols, null, null, CalendarContract.Instances.BEGIN)?.use { c ->
            while (c.moveToNext()) {
                val allDay = c.getInt(4) != 0
                var start = Instant.ofEpochMilli(c.getLong(2))
                var end = Instant.ofEpochMilli(c.getLong(3))
                if (allDay) {
                    start = start.atZone(ZoneOffset.UTC).toLocalDate().atStartOfDay(zone).toInstant()
                    end = end.atZone(ZoneOffset.UTC).toLocalDate().atStartOfDay(zone).toInstant()
                }
                val color = if (c.isNull(6)) "" else String.format("#%06X", c.getInt(6) and 0xFFFFFF)
                out.add(
                    Event(
                        id = c.getLong(0).toString() + "@" + c.getLong(2),
                        title = c.getString(1) ?: "",
                        start = start,
                        end = end,
                        allDay = allDay,
                        calendar = c.getString(5) ?: "",
                        color = color,
                        location = c.getString(7) ?: "",
                    ),
                )
            }
        }
        return out
    }
}
