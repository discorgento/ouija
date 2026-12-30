#!/usr/bin/env python3
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT
"""Puts an X11 window full screen on the first 1920x1080 monitor."""
import ctypes, subprocess, sys, time

import gi

gi.require_version("Gdk", "3.0")
gi.require_version("GdkX11", "3.0")
from gi.repository import Gdk, GdkX11

display = Gdk.Display.get_default()
screen = display.get_default_screen()
ids = subprocess.run(["xprop", "-root", "_NET_CLIENT_LIST"], capture_output=True, text=True, check=True).stdout.split("#")[1].split(",")
for i in (s.strip() for s in ids):
    name = subprocess.run(["xprop", "-id", i, "_NET_WM_NAME"], capture_output=True, text=True).stdout
    if name.strip().endswith('"%s"' % sys.argv[1]):
        break
else:
    sys.exit("window not found: " + sys.argv[1])
monitors = [display.get_monitor(n).get_geometry() for n in range(display.get_n_monitors())]
where = next((g for g in monitors if (g.width, g.height) == (1920, 1080)), None)
if where is None:
    sys.exit("no 1920x1080 monitor")
window = GdkX11.X11Window.foreign_new_for_display(display, int(i, 16))
for step in (window.unfullscreen, lambda: window.move(where.x + 200, where.y + 100), window.fullscreen):
    step()
    display.sync()
    time.sleep(0.5)


# The focus too: some of the app, as the fire of the welcome, moves only with it.
# Asked as a taskbar asks (source 2), the only way the window manager heeds.
class ClientMessage(ctypes.Structure):
    _fields_ = [("type", ctypes.c_int), ("serial", ctypes.c_ulong), ("send_event", ctypes.c_int),
                ("display", ctypes.c_void_p), ("window", ctypes.c_ulong), ("message_type", ctypes.c_ulong),
                ("format", ctypes.c_int), ("data", ctypes.c_long * 5), ("pad", ctypes.c_long * 12)]


x = ctypes.CDLL("libX11.so.6")
x.XOpenDisplay.restype = ctypes.c_void_p
x.XDefaultRootWindow.argtypes = [ctypes.c_void_p]
x.XDefaultRootWindow.restype = ctypes.c_ulong
x.XInternAtom.argtypes = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_int]
x.XInternAtom.restype = ctypes.c_ulong
x.XSendEvent.argtypes = [ctypes.c_void_p, ctypes.c_ulong, ctypes.c_int, ctypes.c_long, ctypes.c_void_p]
x.XCloseDisplay.argtypes = [ctypes.c_void_p]
server = x.XOpenDisplay(None)
event = ClientMessage(type=33, window=int(i, 16), message_type=x.XInternAtom(server, b"_NET_ACTIVE_WINDOW", 0), format=32)
event.data[0] = 2
x.XSendEvent(server, x.XDefaultRootWindow(server), 0, (1 << 19) | (1 << 20), ctypes.byref(event))
x.XCloseDisplay(server)
time.sleep(0.5)
active = subprocess.run(["xprop", "-root", "_NET_ACTIVE_WINDOW"], capture_output=True, text=True).stdout.split()[-1]
if int(active, 16) != int(i, 16):
    sys.exit("the window did not get the focus")
