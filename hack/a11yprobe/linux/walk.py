#!/usr/bin/env python3
"""walk.py <pid>: prints the accessible tree of the app with that process ID, read
through libatspi, as Orca reads it. busctl asks the app directly, and can work where
this does not (#2023). Needs the GObject bindings (gir1.2-atspi-2.0, python3-gi)."""
import sys
import time

import gi

gi.require_version("Atspi", "2.0")
from gi.repository import Atspi  # noqa: E402


def find(pid):
    desktop = Atspi.get_desktop(0)
    for i in range(desktop.get_child_count()):
        app = desktop.get_child_at_index(i)
        if app and app.get_process_id() == pid:
            return app


def walk(node, depth=0):
    """Prints node and what is under it, and returns how many nodes that is."""
    count = node.get_child_count()
    print("  " * depth + f"{node.get_role_name()} {node.get_name()!r} children={count}")
    if count < 0:
        sys.exit("FAIL: a child count below 0 means that the app did not answer")
    nodes = 1
    for i in range(count):
        child = node.get_child_at_index(i)
        if child is None:
            sys.exit(f"FAIL: child {i} could not be read")
        nodes += walk(child, depth + 1)
    return nodes


pid = int(sys.argv[1])
for _ in range(20):
    app = find(pid)
    if app:
        break
    time.sleep(0.5)
else:
    sys.exit(f"FAIL: no app with the process ID {pid} on the accessibility bus")
print("PASS nodes:", walk(app))
