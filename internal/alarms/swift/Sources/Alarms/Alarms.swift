import Foundation
import UserNotifications

// Reminders handed to macOS, to be shown at their time though MyMind is
// closed: UserNotifications' requests with a calendar trigger, under
// identifiers of their own (prefix), so that Set takes back what it handed
// over and nothing the app shows itself. A click on one reaches MyGo's
// OnNotificationClick with its identifier, as one the app showed does,
// MyMind having been opened for it if it was closed. The calls wait on
// the calling thread, a goroutine's, for the center's answers.

func makeScheduler() throws -> any Scheduler { SystemScheduler() }

final class SystemScheduler: Scheduler {
    static let prefix = "mymind.alarm|"
    private let center = UNUserNotificationCenter.current()

    func allowed() throws -> Bool {
        let done = DispatchSemaphore(value: 0)
        var status = UNAuthorizationStatus.notDetermined
        center.getNotificationSettings { settings in
            status = settings.authorizationStatus
            done.signal()
        }
        done.wait()
        switch status {
        case .authorized, .provisional:
            return true
        case .notDetermined:
            var granted = false
            center.requestAuthorization(options: [.alert, .sound]) { ok, _ in
                granted = ok
                done.signal()
            }
            done.wait()
            return granted
        default:
            return false
        }
    }

    func set(alarms: [Alarm]) throws {
        let done = DispatchSemaphore(value: 0)
        var handed: [String] = []
        center.getPendingNotificationRequests { requests in
            handed = requests.map { $0.identifier }.filter { $0.hasPrefix(SystemScheduler.prefix) }
            done.signal()
        }
        done.wait()
        let wanted = Set(alarms.map { SystemScheduler.prefix + $0.id })
        let gone = handed.filter { !wanted.contains($0) }
        if !gone.isEmpty {
            center.removePendingNotificationRequests(withIdentifiers: gone)
        }
        var failed: Error?
        for alarm in alarms {
            let content = UNMutableNotificationContent()
            content.title = alarm.title
            content.body = alarm.body
            content.sound = .default
            content.threadIdentifier = "reminders"
            let when = Calendar.current.dateComponents([.year, .month, .day, .hour, .minute], from: alarm.at)
            let trigger = UNCalendarNotificationTrigger(dateMatching: when, repeats: false)
            // The same identifier again replaces the one handed before.
            let request = UNNotificationRequest(identifier: SystemScheduler.prefix + alarm.id, content: content, trigger: trigger)
            center.add(request) { error in
                if let error { failed = error }
                done.signal()
            }
            done.wait()
        }
        if let failed { throw failed }
    }
}
