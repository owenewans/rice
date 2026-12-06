import QtQuick
import Quickshell
import qs.Common
import qs.Services
import qs.DCommon.Widgets
import qs.Widgets
import qs.Modules.ControlCenter
import qs.Modules.ControlCenter.Widgets
import qs.Modules.Plugins

PluginComponent {
    id: root

    readonly property var daemon: PluginService.pluginDaemonInstances?.["hysteria2"] ?? null
    readonly property var hyState: PluginService.globalVars?.hysteria2?.state ?? ({
            running: false,
            tun: true,
            tunActive: false,
            killSwitchArmed: false,
            activeId: "",
            activeName: "",
            activeServer: "",
            activeUri: "",
            socksPort: 1080,
            httpPort: 8080,
            error: "",
            profiles: []
        })
    readonly property bool isBusy: PluginService.globalVars?.hysteria2?.busy ?? false
    readonly property bool isRunning: hyState.running === true
    readonly property bool blocked: hyState.killSwitchArmed === true && !isRunning
    readonly property bool isEnabled: isRunning || blocked
    readonly property bool tunEnabled: hyState.tun === true
    readonly property bool hasConfig: (hyState.activeId || "").length > 0

    function doToggle() {
        if (daemon)
            daemon.toggle();
        else
            Quickshell.execDetached(["dms", "ipc", "call", "hysteria2", "toggle"]);
    }

    function doSetTun(enabled) {
        if (daemon)
            daemon.setTun(enabled);
        else
            Quickshell.execDetached(["dms", "ipc", "call", "hysteria2", "setTun", enabled ? "true" : "false"]);
    }

    function doSaveUri(uri) {
        const clean = (uri || "").trim();
        if (!clean)
            return;
        if (daemon)
            daemon.add(clean);
        else
            Quickshell.execDetached(["dms", "ipc", "call", "hysteria2", "add", clean]);
    }

    // Control Center tile bindings
    ccWidgetIcon: isRunning ? "vpn_lock" : "vpn_key"
    ccWidgetPrimaryText: "Hysteria2"
    ccWidgetSecondaryText: ""
    ccWidgetIsActive: isEnabled

    onCcWidgetToggled: doToggle()

    onCcWidgetExpanded: {
        if (daemon)
            daemon.refresh();
    }

    ccDetailContent: Component {
        Item {
            id: detailRoot

            readonly property string title: "Hysteria2"
            implicitHeight: detailColumn.implicitHeight

            Column {
                id: detailColumn
                width: parent.width
                spacing: CcMetrics.detailContentGap

                CcGroup {
                    CcToggleRow {
                        iconName: root.isRunning ? "vpn_lock" : "vpn_key"
                        iconColor: root.isRunning ? Theme.primary : Theme.surfaceText
                        text: "VPN"
                        checked: root.isEnabled
                        toggling: root.isBusy
                        enabled: (root.hasConfig || root.blocked) && !root.isBusy
                        onToggled: () => root.doToggle()
                    }

                    CcToggleRow {
                        iconName: "alt_route"
                        iconColor: root.tunEnabled ? Theme.primary : Theme.surfaceText
                        text: "TUN"
                        checked: root.tunEnabled
                        toggling: root.isBusy
                        enabled: !root.isBusy
                        onToggled: checked => root.doSetTun(checked)
                    }
                }

                StyledRect {
                    width: parent.width
                    visible: (root.hyState.error || "").length > 0
                    height: errLabel.implicitHeight + Theme.spacingM * 2
                    radius: Theme.cornerRadius
                    color: Theme.errorContainer

                    StyledText {
                        id: errLabel
                        anchors.fill: parent
                        anchors.margins: Theme.spacingM
                        text: root.hyState.error || ""
                        color: Theme.onErrorContainer
                        font.pixelSize: Theme.fontSizeSmall
                        wrapMode: Text.Wrap
                    }
                }

                Row {
                    width: parent.width
                    spacing: Theme.spacingS

                    DTextField {
                        id: ccUriInput
                        width: parent.width - ccSaveBtn.width - parent.spacing
                        placeholderText: "hy2://auth@host:port/#name"
                        Component.onCompleted: text = root.hyState.activeUri || ""
                        Connections {
                            target: root
                            function onHyStateChanged() {
                                if (!ccUriInput.getActiveFocus())
                                    ccUriInput.text = root.hyState.activeUri || "";
                            }
                        }
                        onAccepted: root.doSaveUri(ccUriInput.text)
                    }

                    DButton {
                        id: ccSaveBtn
                        text: "Save"
                        minimumWidth: 68
                        height: ccUriInput.height
                        onClicked: root.doSaveUri(ccUriInput.text)
                    }
                }
            }
        }
    }

    // DankBar widgets
    horizontalBarPill: Component {
        Row {
            spacing: Theme.spacingXS

            DIcon {
                name: root.isRunning ? "vpn_lock" : "vpn_key"
                color: root.isRunning ? Theme.primary : Theme.surfaceVariantText
                size: root.iconSize
                anchors.verticalCenter: parent.verticalCenter
            }

            StyledText {
                text: root.isRunning ? (root.hyState.activeName || "hy2") : "hy2"
                color: root.isRunning ? Theme.primary : Theme.surfaceText
                font.pixelSize: root.textSize
                anchors.verticalCenter: parent.verticalCenter
            }
        }
    }

    verticalBarPill: Component {
        Column {
            spacing: Theme.spacingXS

            DIcon {
                name: root.isRunning ? "vpn_lock" : "vpn_key"
                color: root.isRunning ? Theme.primary : Theme.surfaceVariantText
                size: root.iconSize
                anchors.horizontalCenter: parent.horizontalCenter
            }

            StyledText {
                text: "hy2"
                color: root.isRunning ? Theme.primary : Theme.surfaceText
                font.pixelSize: root.textSize
                anchors.horizontalCenter: parent.horizontalCenter
            }
        }
    }

    popoutWidth: 340

    popoutContent: Component {
        PopoutComponent {
            headerText: "Hysteria2"

            Column {
                width: parent.width
                spacing: Theme.spacingS

                StyledRect {
                    width: parent.width
                    height: toggleCol.implicitHeight + Theme.spacingS * 2
                    radius: Theme.cornerRadius
                    color: Theme.chipSurface

                    Column {
                        id: toggleCol
                        anchors.fill: parent
                        anchors.margins: Theme.spacingS
                        spacing: Theme.spacingXS

                        DToggle {
                            width: parent.width
                            text: "VPN"
                            checked: root.isEnabled
                            toggling: root.isBusy
                            enabled: (root.hasConfig || root.blocked) && !root.isBusy
                            onToggled: () => root.doToggle()
                        }

                        DToggle {
                            width: parent.width
                            text: "TUN"
                            checked: root.tunEnabled
                            toggling: root.isBusy
                            enabled: !root.isBusy
                            onToggled: checked => root.doSetTun(checked)
                        }
                    }
                }

                StyledRect {
                    width: parent.width
                    visible: (root.hyState.error || "").length > 0
                    height: popErrText.implicitHeight + Theme.spacingS * 2
                    radius: Theme.cornerRadius
                    color: Theme.errorContainer

                    StyledText {
                        id: popErrText
                        anchors.fill: parent
                        anchors.margins: Theme.spacingS
                        text: root.hyState.error || ""
                        color: Theme.onErrorContainer
                        font.pixelSize: Theme.fontSizeSmall
                        wrapMode: Text.Wrap
                    }
                }

                Row {
                    width: parent.width
                    spacing: Theme.spacingXS

                    DTextField {
                        id: uriInput
                        width: parent.width - saveBtn.width - parent.spacing
                        placeholderText: "hy2://auth@host:port/#name"
                        Component.onCompleted: text = root.hyState.activeUri || ""
                        Connections {
                            target: root
                            function onHyStateChanged() {
                                if (!uriInput.getActiveFocus())
                                    uriInput.text = root.hyState.activeUri || "";
                            }
                        }
                        onAccepted: root.doSaveUri(uriInput.text)
                    }

                    DButton {
                        id: saveBtn
                        text: "Save"
                        minimumWidth: 64
                        height: uriInput.height
                        onClicked: root.doSaveUri(uriInput.text)
                    }
                }
            }
        }
    }
}
