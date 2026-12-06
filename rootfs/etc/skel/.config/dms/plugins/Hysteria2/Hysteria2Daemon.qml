import QtQuick
import Quickshell
import Quickshell.Io
import qs.Common
import qs.Services
import qs.Modules.Plugins

PluginComponent {
    id: root

    readonly property string ctlPath: Paths.strip(Qt.resolvedUrl("hy2ctl"))
    property bool busy: false
    property bool _notifyNext: false
    property var _queue: []

    function _setBusy(v) {
        busy = v;
        PluginService.setGlobalVar("hysteria2", "busy", v);
    }

    function _applyStateJson(rawText, notifyUser) {
        const trimmed = (rawText || "").trim();
        if (!trimmed)
            return;
        try {
            const parsed = JSON.parse(trimmed);
            PluginService.setGlobalVar("hysteria2", "state", parsed);
            if (notifyUser) {
                if (parsed.error) {
                    ToastService.showError("Hysteria2", parsed.error);
                }
            }
        } catch (e) {
            console.warn("Hysteria2 JSON parse failed:", e, trimmed);
        }
    }

    function _runCmd(args, notifyUser) {
        if (cmdProc.running) {
            // Drop duplicate status polls; queue user actions
            if (args.length === 1 && args[0] === "status")
                return;
            _queue.push({ args: args, notify: notifyUser });
            return;
        }
        _notifyNext = !!notifyUser;
        if (!(args.length === 1 && args[0] === "status"))
            _setBusy(true);
        cmdProc.command = [ctlPath].concat(args);
        cmdProc.running = true;
    }

    function refresh() {
        _runCmd(["status"], false);
        return "ok";
    }

    function toggle() {
        _runCmd(["toggle"], true);
        return "ok";
    }

    function start(profileId) {
        if (profileId)
            _runCmd(["start", profileId], true);
        else
            _runCmd(["start"], true);
        return "ok";
    }

    function stop() {
        _runCmd(["stop"], true);
        return "ok";
    }

    function select(profileId) {
        if (!profileId)
            return "error: missing id";
        _runCmd(["select", profileId], false);
        return "ok";
    }

    function setTun(enabled) {
        _runCmd(["set-tun", enabled ? "1" : "0"], true);
        return "ok";
    }

    function add(uri) {
        if (!uri || !uri.trim())
            return "error: empty uri";
        _runCmd(["add", uri.trim()], true);
        return "ok";
    }

    function remove(profileId) {
        if (!profileId)
            return "error: missing id";
        _runCmd(["remove", profileId], false);
        return "ok";
    }

    function setPorts(socksPort, httpPort) {
        _runCmd(["set-ports", String(socksPort), String(httpPort)], false);
        return "ok";
    }

    Process {
        id: cmdProc
        property string _out: ""
        property string _err: ""

        stdout: StdioCollector {
            onStreamFinished: cmdProc._out = text
        }

        stderr: StdioCollector {
            onStreamFinished: cmdProc._err = text
        }

        onExited: exitCode => {
            const wasNotify = root._notifyNext;
            root._notifyNext = false;
            root._setBusy(false);
            if (cmdProc._out.trim()) {
                root._applyStateJson(cmdProc._out, wasNotify);
            } else if (exitCode !== 0 && cmdProc._err.trim()) {
                ToastService.showError("Hysteria2 Error", cmdProc._err.trim());
            }
            cmdProc._out = "";
            cmdProc._err = "";
            if (root._queue.length > 0) {
                const next = root._queue.shift();
                root._runCmd(next.args, next.notify);
            }
        }
    }

    Timer {
        interval: 2500
        repeat: true
        running: true
        onTriggered: root.refresh()
    }

    IpcHandler {
        target: "hysteria2"

        function status(): string {
            root.refresh();
            return JSON.stringify(PluginService.globalVars?.hysteria2?.state ?? {});
        }

        function toggle(): string {
            return root.toggle();
        }

        function start(): string {
            return root.start("");
        }

        function stop(): string {
            return root.stop();
        }

        function select(profileId: string): string {
            return root.select(profileId);
        }

        function setTun(enabled: bool): string {
            return root.setTun(enabled);
        }

        function add(uri: string): string {
            return root.add(uri);
        }

        function remove(profileId: string): string {
            return root.remove(profileId);
        }
    }

    Component.onCompleted: {
        refresh();
    }
}
