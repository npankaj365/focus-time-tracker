import Cocoa

struct TimerState: Codable {
    let isRunning: Bool
    let sessionId: String?
    let startTime: Int64?
    let endTime: Int64?
    let duration: Int?
    let category: String?
}

class AppDelegate: NSObject, NSApplicationDelegate {
    var statusItem: NSStatusItem!
    var startItem: NSMenuItem!
    var stopItem: NSMenuItem!
    var todayItem: NSMenuItem!
    var pollTimer: Timer?
    var wasRunning = false

    func hourglassIcon() -> NSImage {
        // 16x16 template image — minimal hourglass
        let img = NSImage(size: NSSize(width: 16, height: 16), flipped: false) { rect in
            NSColor.black.setStroke()
            let path = NSBezierPath()
            path.lineWidth = 1.2

            // Top bar
            path.move(to: NSPoint(x: 3, y: 14))
            path.line(to: NSPoint(x: 13, y: 14))

            // Top triangle sides
            path.move(to: NSPoint(x: 3.5, y: 13.5))
            path.line(to: NSPoint(x: 8, y: 8))
            path.move(to: NSPoint(x: 12.5, y: 13.5))
            path.line(to: NSPoint(x: 8, y: 8))

            // Bottom triangle sides
            path.move(to: NSPoint(x: 3.5, y: 2.5))
            path.line(to: NSPoint(x: 8, y: 8))
            path.move(to: NSPoint(x: 12.5, y: 2.5))
            path.line(to: NSPoint(x: 8, y: 8))

            // Bottom bar
            path.move(to: NSPoint(x: 3, y: 2))
            path.line(to: NSPoint(x: 13, y: 2))

            path.stroke()
            return true
        }
        img.isTemplate = true
        return img
    }

    func applicationDidFinishLaunching(_ notification: Notification) {
        statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        statusItem.button?.image = hourglassIcon()
        statusItem.button?.imagePosition = .imageLeading
        statusItem.button?.font = NSFont.monospacedDigitSystemFont(ofSize: 12, weight: .medium)

        let menu = NSMenu()

        startItem = NSMenuItem(title: "Start 25m", action: #selector(start25), keyEquivalent: "s")
        startItem.target = self
        menu.addItem(startItem)

        let start50 = NSMenuItem(title: "Start 50m", action: #selector(start50), keyEquivalent: "")
        start50.target = self
        menu.addItem(start50)

        stopItem = NSMenuItem(title: "Stop", action: #selector(stopTimer), keyEquivalent: "x")
        stopItem.target = self
        stopItem.isEnabled = false
        menu.addItem(stopItem)

        menu.addItem(NSMenuItem.separator())

        todayItem = NSMenuItem(title: "Today: --", action: nil, keyEquivalent: "")
        todayItem.isEnabled = false
        menu.addItem(todayItem)

        menu.addItem(NSMenuItem.separator())

        let quit = NSMenuItem(title: "Quit", action: #selector(quitApp), keyEquivalent: "q")
        quit.target = self
        menu.addItem(quit)

        statusItem.menu = menu

        pollTimer = Timer.scheduledTimer(withTimeInterval: 1.0, repeats: true) { [weak self] _ in
            self?.tick()
        }
        tick()
    }

    func readState() -> TimerState? {
        let home = FileManager.default.homeDirectoryForCurrentUser
        let path = home.appendingPathComponent(".focus/state.json")
        guard let data = try? Data(contentsOf: path) else { return nil }
        return try? JSONDecoder().decode(TimerState.self, from: data)
    }

    func tick() {
        let state = readState() ?? TimerState(isRunning: false, sessionId: nil, startTime: nil, endTime: nil, duration: nil, category: nil)

        let running: Bool
        if state.isRunning, let endTime = state.endTime {
            let remaining = TimeInterval(endTime) / 1000.0 - Date().timeIntervalSince1970
            if remaining > 0 {
                let m = Int(remaining) / 60
                let s = Int(remaining) % 60
                statusItem.button?.title = String(format: " %d:%02d", m, s)
                startItem.isEnabled = false
                stopItem.isEnabled = true
                running = true
            } else {
                statusItem.button?.title = ""
                startItem.isEnabled = true
                stopItem.isEnabled = false
                running = false
            }
        } else {
            statusItem.button?.title = ""
            startItem.isEnabled = true
            stopItem.isEnabled = false
            running = false
        }

        // Refresh on state transition (timer just completed) or every 30s
        if wasRunning && !running {
            refreshToday()
        } else if Int(Date().timeIntervalSince1970) % 30 == 0 {
            refreshToday()
        }
        wasRunning = running
    }

    func refreshToday() {
        DispatchQueue.global().async { [weak self] in
            let task = Process()
            task.executableURL = URL(fileURLWithPath: "/usr/local/bin/focus")
            task.arguments = ["status"]
            let pipe = Pipe()
            task.standardOutput = pipe
            task.standardError = pipe
            try? task.run()
            task.waitUntilExit()

            let data = pipe.fileHandleForReading.readDataToEndOfFile()
            let output = String(data: data, encoding: .utf8) ?? ""

            var summary = "Today: 0 sessions"
            for line in output.components(separatedBy: "\n") {
                if line.hasPrefix("Today:") {
                    summary = line.trimmingCharacters(in: .whitespaces)
                    break
                }
            }

            DispatchQueue.main.async {
                self?.todayItem.title = summary
            }
        }
    }

    func runFocus(_ args: [String]) {
        DispatchQueue.global().async {
            let task = Process()
            task.executableURL = URL(fileURLWithPath: "/usr/local/bin/focus")
            task.arguments = args
            try? task.run()
            task.waitUntilExit()
        }
    }

    @objc func start25() { runFocus(["start", "25", "-c", "Research"]); refreshToday() }
    @objc func start50() { runFocus(["start", "50", "-c", "Research"]); refreshToday() }
    @objc func stopTimer() { runFocus(["stop"]); refreshToday() }
    @objc func quitApp() { NSApplication.shared.terminate(nil) }
}

let app = NSApplication.shared
let delegate = AppDelegate()
app.delegate = delegate
app.setActivationPolicy(.accessory)
app.run()
