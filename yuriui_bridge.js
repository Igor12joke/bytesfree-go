// YuriUI Iframe & YP Economy Bridge for TurboWarp (load via Custom Extension -> Unsandboxed)
(function (Scratch) {
  "use strict";

  let ypBalance = 100;
  let lastMessage = "";
  let frameEl = null;

  window.addEventListener("message", (event) => {
    const msg = String(event.data || "").trim();
    lastMessage = msg;
    const sendMatch = msg.match(/^send\.money\((\d+)\)$/);
    if (sendMatch) {
      ypBalance += Number(sendMatch[1]);
      if (event.source) event.source.postMessage("success", "*");
      return;
    }
    const remMatch = msg.match(/^rem\.money\((\d+)\)$/);
    if (remMatch) {
      const cost = Number(remMatch[1]);
      if (ypBalance >= cost) {
        ypBalance -= cost;
        if (event.source) event.source.postMessage("success", "*");
      } else {
        if (event.source) event.source.postMessage("notenough", "*");
      }
    }
  });

  class YuriUIBridge {
    getInfo() {
      return {
        id: "yuriuibridge",
        name: "YuriUI Bridge",
        color1: "#4c66f5",
        blocks: [
          {
            opcode: "openAppUrl",
            blockType: Scratch.BlockType.COMMAND,
            text: "open YuriUI app URL [URL]",
            arguments: { URL: { type: Scratch.ArgumentType.STRING, defaultValue: "http://127.0.0.1:8080/tariff" } }
          },
          {
            opcode: "closeApp",
            blockType: Scratch.BlockType.COMMAND,
            text: "close YuriUI app"
          },
          {
            opcode: "getYP",
            blockType: Scratch.BlockType.REPORTER,
            text: "YuriUI YP balance"
          },
          {
            opcode: "addYP",
            blockType: Scratch.BlockType.COMMAND,
            text: "add [AMOUNT] YP",
            arguments: { AMOUNT: { type: Scratch.ArgumentType.NUMBER, defaultValue: 50 } }
          }
        ]
      };
    }

    openAppUrl(args) {
      this.closeApp();
      frameEl = document.createElement("iframe");
      frameEl.src = String(args.URL);
      frameEl.style.cssText = "position:fixed;inset:48px 24px 64px 24px;width:calc(100% - 48px);height:calc(100% - 112px);border:none;border-radius:18px;z-index:9999;box-shadow:0 20px 50px rgba(0,0,0,0.5);";
      document.body.appendChild(frameEl);
    }

    closeApp() {
      if (frameEl && frameEl.parentNode) frameEl.parentNode.removeChild(frameEl);
      frameEl = null;
    }

    getYP() { return ypBalance; }
    addYP(args) { ypBalance += Number(args.AMOUNT) || 0; }
  }

  Scratch.extensions.register(new YuriUIBridge());
})(Scratch);
