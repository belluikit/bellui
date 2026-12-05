# If PREFIX isn't provided, we check for $(DESTDIR)/usr/local and use that if it exists.
# Otherwise we fall back to using /usr.

LOCAL != test -d $(DESTDIR)/usr/local && echo -n "/local" || echo -n ""
LOCAL ?= $(shell test -d $(DESTDIR)/usr/local && echo "/local" || echo "")
PREFIX ?= /usr$(LOCAL)

AppID := {{ .AppID | printf "%q" }}
Exec := {{ .Exec | printf "%q" }}
Icon := {{ .Icon | printf "%q" }}

default:
	# User install
	# Run "make user-install" to install in ~/.local/
	# Run "make user-uninstall" to uninstall from ~/.local/
	#
	# System install
	# Run "sudo make install" to install the application.
	# Run "sudo make uninstall" to uninstall the application.

install:
	install -Dm00644 usr/{{.Local}}share/applications/$(AppID).desktop $(DESTDIR)$(PREFIX)/share/applications/$(AppID).desktop
{{- if .BundleCEF}}
	# The binary lives with its own CEF payload in lib/$(AppID), and bin
	# holds a link to it: CEF is found beside the binary's real path, so two
	# applications never share, overwrite or remove each other's (bellui #151, the #432 item).
	install -Dm00755 usr/{{.Local}}bin/$(Exec) $(DESTDIR)$(PREFIX)/lib/$(AppID)/$(Exec)
	mkdir -p $(DESTDIR)$(PREFIX)/bin
	ln -sf ../lib/$(AppID)/$(Exec) $(DESTDIR)$(PREFIX)/bin/$(Exec)
{{- else}}
	install -Dm00755 usr/{{.Local}}bin/$(Exec) $(DESTDIR)$(PREFIX)/bin/$(Exec)
{{- end}}
	install -Dm00644 usr/{{.Local}}share/pixmaps/$(Icon) $(DESTDIR)$(PREFIX)/share/pixmaps/$(Icon)
{{- if .Credits}}
	install -Dm00644 usr/{{.Local}}share/doc/$(AppID)/CREDITS $(DESTDIR)$(PREFIX)/share/doc/$(AppID)/CREDITS
{{- end}}
{{- if .BundleLibs}}
	# The shared libraries the application loads, such as FFmpeg's (bellui #1101).
	mkdir -p $(DESTDIR)$(PREFIX)/lib/$(AppID)
	cp -r usr/{{.Local}}lib/$(AppID)/. $(DESTDIR)$(PREFIX)/lib/$(AppID)/
{{- end}}
{{- if .BundleCEF}}
	# The CEF payload: the web engine this application bundles (bellui #107).
	mkdir -p $(DESTDIR)$(PREFIX)/lib/$(AppID)/cef
	cp -r usr/{{.Local}}bin/cef/. $(DESTDIR)$(PREFIX)/lib/$(AppID)/cef/
	# Chromium's sandbox needs its helper setuid root. Best effort: without
	# it the application still runs, with the sandbox disabled and a notice.
	-chown root:root $(DESTDIR)$(PREFIX)/lib/$(AppID)/cef/chrome-sandbox && chmod 4755 $(DESTDIR)$(PREFIX)/lib/$(AppID)/cef/chrome-sandbox
{{- end}}
uninstall:
	-rm $(DESTDIR)$(PREFIX)/share/applications/$(AppID).desktop
	-rm $(DESTDIR)$(PREFIX)/bin/$(Exec)
	-rm $(DESTDIR)$(PREFIX)/share/pixmaps/$(Icon)
{{- if .Credits}}
	-rm $(DESTDIR)$(PREFIX)/share/doc/$(AppID)/CREDITS
	-rmdir $(DESTDIR)$(PREFIX)/share/doc/$(AppID)
{{- end}}
{{- if or .BundleLibs .BundleCEF}}
	-rm -r $(DESTDIR)$(PREFIX)/lib/$(AppID)
{{- end}}

user-install:
	install -Dm00644 usr/{{.Local}}share/applications/$(AppID).desktop $(DESTDIR)$(HOME)/.local/share/applications/$(AppID).desktop
{{- if .BundleCEF}}
	install -Dm00755 usr/{{.Local}}bin/$(Exec) $(DESTDIR)$(HOME)/.local/lib/$(AppID)/$(Exec)
	mkdir -p $(DESTDIR)$(HOME)/.local/bin
	ln -sf ../lib/$(AppID)/$(Exec) $(DESTDIR)$(HOME)/.local/bin/$(Exec)
{{- else}}
	install -Dm00755 usr/{{.Local}}bin/$(Exec) $(DESTDIR)$(HOME)/.local/bin/$(Exec)
{{- end}}
	install -Dm00644 usr/{{.Local}}share/pixmaps/$(Icon) $(DESTDIR)$(HOME)/.local/share/icons/$(Icon)
	sed -i -e "s,Exec=$(Exec),Exec=$(DESTDIR)$(HOME)/.local/bin/$(Exec),g" $(DESTDIR)$(HOME)/.local/share/applications/$(AppID).desktop
{{- if .Credits}}
	install -Dm00644 usr/{{.Local}}share/doc/$(AppID)/CREDITS $(DESTDIR)$(HOME)/.local/share/doc/$(AppID)/CREDITS
{{- end}}
{{- if .BundleLibs}}
	mkdir -p $(DESTDIR)$(HOME)/.local/lib/$(AppID)
	cp -r usr/{{.Local}}lib/$(AppID)/. $(DESTDIR)$(HOME)/.local/lib/$(AppID)/
{{- end}}
{{- if .BundleCEF}}
	# A user install cannot make the sandbox helper setuid root; the
	# application runs with the CEF sandbox disabled and says so.
	mkdir -p $(DESTDIR)$(HOME)/.local/lib/$(AppID)/cef
	cp -r usr/{{.Local}}bin/cef/. $(DESTDIR)$(HOME)/.local/lib/$(AppID)/cef/
{{- end}}

user-uninstall:
	-rm $(DESTDIR)$(HOME)/.local/share/applications/$(AppID).desktop
	-rm $(DESTDIR)$(HOME)/.local/bin/$(Exec)
	-rm $(DESTDIR)$(HOME)/.local/share/icons/$(Icon)
{{- if .Credits}}
	-rm $(DESTDIR)$(HOME)/.local/share/doc/$(AppID)/CREDITS
	-rmdir $(DESTDIR)$(HOME)/.local/share/doc/$(AppID)
{{- end}}
{{- if or .BundleLibs .BundleCEF}}
	-rm -r $(DESTDIR)$(HOME)/.local/lib/$(AppID)
{{- end}}
