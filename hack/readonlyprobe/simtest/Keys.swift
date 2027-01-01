import XCTest

// Presses the keys of a hardware keyboard in hack/readonlyprobe, which must be
// in front, or in the app APP names. KEYS is a list separated by ";", one step each:
//
//	tap:X:Y  hold:X:Y      touch a point, in points
//	text:abc               type letters, one key at a time
//	soft:abc               tap letters on the on-screen keyboard, in the case it shows
//	cmd+a  cmd+shift+z     a key with modifiers (cmd, shift, ctrl, alt)
//	tab  left  right       a key with a name
//	wait:S                 wait S seconds
//
// Each step prints "KEYS <time> done <step>", for run.sh to put beside the
// probe's own log.
final class Keys: XCTestCase {
    let app = XCUIApplication(
        bundleIdentifier: ProcessInfo.processInfo.environment["APP"] ?? "io.bellui.readonlyprobe")
    let named: [String: XCUIKeyboardKey] = [
        "tab": .tab, "left": .leftArrow, "right": .rightArrow, "up": .upArrow, "down": .downArrow,
    ]
    let modifiers: [String: XCUIElement.KeyModifierFlags] = [
        "cmd": .command, "shift": .shift, "ctrl": .control, "alt": .option,
    ]

    func testKeys() throws {
        XCTAssertEqual(app.state, .runningForeground, "the probe must be in front")
        let format = DateFormatter()
        format.dateFormat = "yyyy/MM/dd HH:mm:ss"
        let keys = try XCTUnwrap(ProcessInfo.processInfo.environment["KEYS"])
        // The first key of a run is lost, or loses its modifiers, in a native app
        // too. So press one that means nothing.
        app.typeKey(.F5, modifierFlags: [])
        Thread.sleep(forTimeInterval: 2)
        for step in keys.split(separator: ";").map(String.init) {
            try run(step)
            Thread.sleep(forTimeInterval: 0.9)
            print("KEYS \(format.string(from: Date())) done \(step)")
        }
    }

    func run(_ step: String) throws {
        let args = step.split(separator: ":").map(String.init)
        switch args[0] {
        case "tap", "hold":
            let offset = CGVector(dx: try XCTUnwrap(Double(args[1])), dy: try XCTUnwrap(Double(args[2])))
            let point = app.coordinate(withNormalizedOffset: .zero).withOffset(offset)
            if args[0] == "tap" { point.tap() } else { point.press(forDuration: 1.2) }
        case "text":
            for c in args[1] { app.typeKey(String(c), modifierFlags: []) }
        case "soft":
            for c in args[1] {
                let upper = app.keyboards.keys[String(c).uppercased()], lower = app.keyboards.keys[String(c).lowercased()]
                XCTAssertTrue(upper.waitForExistence(timeout: 2) || lower.exists, "no key \(c): is the keyboard up?")
                let key = upper.exists ? upper : lower
                print("SOFT \(key.label)") // a password's text is not logged, so this is its case
                key.tap()
            }
        case "wait":
            Thread.sleep(forTimeInterval: try XCTUnwrap(Double(args[1])))
        default:
            var parts = step.split(separator: "+").map(String.init)
            let key = parts.removeLast()
            var flags: XCUIElement.KeyModifierFlags = []
            for m in parts { flags.insert(try XCTUnwrap(modifiers[m], "unknown modifier \(m)")) }
            if let k = named[key] {
                app.typeKey(k, modifierFlags: flags)
            } else {
                app.typeKey(key, modifierFlags: flags)
            }
        }
    }
}
