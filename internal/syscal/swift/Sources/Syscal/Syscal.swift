import AppKit
import EventKit
import Foundation

// The system's calendars, read by EventKit: the user is asked once
// (NSCalendarsFullAccessUsageDescription, mygo.json), and the hardened
// runtime needs the entitlement of calendars (Entitlements.plist). Access
// waits for the answer on the calling thread, a goroutine's: the prompt
// is the main thread's, which goes on.

func makeCalendars() throws -> any Calendars { SystemCalendars() }

final class SystemCalendars: Calendars {
    private let store = EKEventStore()

    func access(ask: Bool) throws -> Bool {
        let status = EKEventStore.authorizationStatus(for: .event)
        if #available(macOS 14.0, *) {
            if status == .fullAccess { return true }
        } else if status == .authorized {
            return true
        }
        if status != .notDetermined || !ask { return false }
        let done = DispatchSemaphore(value: 0)
        var granted = false
        let answer: (Bool, Error?) -> Void = { ok, _ in
            granted = ok
            done.signal()
        }
        if #available(macOS 14.0, *) {
            store.requestFullAccessToEvents(completion: answer)
        } else {
            store.requestAccess(to: .event, completion: answer)
        }
        done.wait()
        return granted
    }

    func events(from: Date, to: Date) throws -> [Event] {
        let match = store.predicateForEvents(withStart: from, end: to, calendars: nil)
        return store.events(matching: match).map { e in
            var start: Date = e.startDate
            var end: Date = e.endDate
            if e.isAllDay { // EventKit's ends at its last day's end: the next day's midnight, as Go reads it
                let cal = Foundation.Calendar.current
                start = cal.startOfDay(for: start)
                end = cal.date(byAdding: .day, value: 1, to: cal.startOfDay(for: end)) ?? end
            }
            return Event(
                id: (e.eventIdentifier ?? "") + "@" + String(Int(start.timeIntervalSince1970)),
                title: e.title ?? "",
                start: start,
                end: end,
                allDay: e.isAllDay,
                calendar: e.calendar?.title ?? "",
                color: hex(e.calendar?.color),
                location: e.location ?? ""
            )
        }
    }

    private func hex(_ c: NSColor?) -> String {
        guard let c = c?.usingColorSpace(.sRGB) else { return "" }
        return String(format: "#%02X%02X%02X", Int(c.redComponent * 255), Int(c.greenComponent * 255), Int(c.blueComponent * 255))
    }
}
