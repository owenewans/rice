import QtQuick
import Quickshell
import qs.Common
import qs.Services
import qs.DCommon.Widgets
import qs.Modules.Plugins

PluginSettings {
    id: root
    pluginId: "hysteria2"

    readonly property var daemon: PluginService.pluginDaemonInstances?.["hysteria2"] ?? null
    readonly property var hyState: PluginService.globalVars?.hysteria2?.state ?? ({
            running: false,
            tun: true,
            activeUri: "",
            socksPort: 1080,
            httpPort: 8080
        })

    StyledText {
        text: "Hysteria2 VPN"
        font.pixelSize: Theme.fontSizeLarge
        font.weight: Theme.fontWeightBold
        color: Theme.surfaceText
    }

    DToggle {
        width: parent.width
        text: "TUN"
        checked: root.hyState.tun === true
        enabled: !PluginService.globalVars?.hysteria2?.busy
        onToggled: checked => {
            if (root.daemon)
                root.daemon.setTun(checked);
            else
                Quickshell.execDetached(["dms", "ipc", "call", "hysteria2", "setTun", checked ? "true" : "false"]);
        }
    }

    Row {
        width: parent.width
        spacing: Theme.spacingS

        DTextField {
            id: settingsUriField
            width: parent.width - settingsSaveBtn.width - parent.spacing
            placeholderText: "hy2://auth@host:443/#name"
            Component.onCompleted: text = root.hyState.activeUri || ""
            Connections {
                target: root
                function onHyStateChanged() {
                    if (!settingsUriField.getActiveFocus())
                        settingsUriField.text = root.hyState.activeUri || "";
                }
            }
            onAccepted: {
                if (root.daemon && settingsUriField.text.trim())
                    root.daemon.add(settingsUriField.text.trim());
            }
        }

        DButton {
            id: settingsSaveBtn
            text: "Save"
            minimumWidth: 72
            height: settingsUriField.height
            onClicked: {
                if (root.daemon && settingsUriField.text.trim())
                    root.daemon.add(settingsUriField.text.trim());
            }
        }
    }

    Row {
        width: parent.width
        spacing: Theme.spacingS

        DTextField {
            id: socksField
            width: 140
            labelText: "SOCKS5 port"
            text: String(root.hyState.socksPort || 1080)
        }

        DTextField {
            id: httpField
            width: 140
            labelText: "HTTP port"
            text: String(root.hyState.httpPort || 8080)
        }

        DButton {
            text: "Apply"
            anchors.bottom: parent.bottom
            height: socksField.controlHeight
            onClicked: {
                if (root.daemon)
                    root.daemon.setPorts(socksField.text, httpField.text);
            }
        }
    }
}
