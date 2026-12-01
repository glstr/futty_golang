import {
  _decorator,
  Button,
  Camera,
  Canvas,
  Color,
  Component,
  Label,
  Layers,
  Node,
  ResolutionPolicy,
  UITransform,
  Widget,
  director,
  sys,
  view,
} from "cc";
import { loadFromStorage } from "../save/local-save";
import { StorageLike } from "../save/local-save";
import { Save } from "../day/types";
import { buildHallView, commitHallAction } from "./hall-view";
import { HallButtonId, HallTab } from "./hall-view";

const { ccclass } = _decorator;

const DESIGN_W = 720;
const DESIGN_H = 1280;
const BTN_H = 48;
const BTN_GAP = 8;

function cocosStorage(): StorageLike {
  return sys.localStorage;
}

@ccclass("Hall")
export class Hall extends Component {
  private save!: Save;
  private selectedTab: HallTab = "morning";
  private topLabel: Label | null = null;
  private todoLabel: Label | null = null;
  private tabLabels: Label[] = [];
  private actionRoot: Node | null = null;

  onLoad() {
    this.buildShell();
    this.reloadFromStorage();
  }

  private now(): number {
    return Date.now();
  }

  private reloadFromStorage() {
    this.save = loadFromStorage(cocosStorage(), this.now());
    this.selectedTab = this.save.phase;
    this.refresh();
  }

  private buildShell() {
    view.setDesignResolutionSize(
      DESIGN_W,
      DESIGN_H,
      ResolutionPolicy.SHOW_ALL,
    );

    const canvas = new Node("HallCanvas");
    canvas.layer = Layers.Enum.UI_2D;
    const canvasUt = canvas.addComponent(UITransform);
    canvasUt.setContentSize(DESIGN_W, DESIGN_H);
    const canvasComp = canvas.addComponent(Canvas);

    const camNode = new Node("HallUICamera");
    camNode.layer = Layers.Enum.UI_2D;
    camNode.setPosition(0, 0, 1000);
    const cam = camNode.addComponent(Camera);
    cam.projection = Camera.ProjectionType.ORTHO;
    cam.orthoHeight = DESIGN_H / 2;
    cam.near = 1;
    cam.far = 2000;
    cam.priority = 10;
    cam.clearFlags = Camera.ClearFlag.SOLID_COLOR;
    cam.clearColor = new Color(36, 32, 28, 255);
    cam.visibility = Layers.Enum.UI_2D;
    canvasComp.cameraComponent = cam;
    canvas.addChild(camNode);

    // Avoid the template 3D camera clearing over the hall UI.
    const scene = director.getScene();
    if (scene) {
      for (const other of scene.getComponentsInChildren(Camera)) {
        if (other !== cam) {
          other.enabled = false;
        }
      }
    }

    const widget = canvas.addComponent(Widget);
    widget.isAlignTop = true;
    widget.isAlignBottom = true;
    widget.isAlignLeft = true;
    widget.isAlignRight = true;
    widget.top = 0;
    widget.bottom = 0;
    widget.left = 0;
    widget.right = 0;

    this.node.addChild(canvas);

    const top = this.makeLabel("TopBar", canvas, 22);
    top.node.setPosition(0, DESIGN_H / 2 - 80, 0);
    top.node.getComponent(UITransform)!.setContentSize(DESIGN_W - 40, 120);
    top.overflow = Label.Overflow.RESIZE_HEIGHT;
    this.topLabel = top;

    const todo = this.makeLabel("Todo", canvas, 26);
    todo.node.setPosition(0, DESIGN_H / 2 - 200, 0);
    todo.node.getComponent(UITransform)!.setContentSize(DESIGN_W - 40, 60);
    todo.color = new Color(232, 200, 120, 255);
    this.todoLabel = todo;

    const tabRow = new Node("Tabs");
    tabRow.layer = Layers.Enum.UI_2D;
    tabRow.addComponent(UITransform).setContentSize(DESIGN_W - 40, 56);
    tabRow.setPosition(0, DESIGN_H / 2 - 280, 0);
    canvas.addChild(tabRow);
    this.tabLabels = [];
    const tabIds: HallTab[] = ["morning", "midday", "settle"];
    const tabTitles = ["早堂", "中堂", "日结"];
    const tabW = 200;
    for (let i = 0; i < 3; i++) {
      const id = tabIds[i]!;
      const btn = this.makeButton(tabTitles[i]!, tabRow, tabW, 52);
      btn.node.setPosition((i - 1) * (tabW + 12), 0, 0);
      btn.node.on(Button.EventType.CLICK, () => this.onTab(id), this);
      this.tabLabels.push(btn.node.getChildByName("Label")!.getComponent(Label)!);
    }

    this.actionRoot = new Node("Actions");
    this.actionRoot.layer = Layers.Enum.UI_2D;
    this.actionRoot.addComponent(UITransform).setContentSize(DESIGN_W - 40, 700);
    this.actionRoot.setPosition(0, 40, 0);
    canvas.addChild(this.actionRoot);
  }

  private onTab(tab: HallTab) {
    this.selectedTab = tab;
    this.refresh();
  }

  private onAction(id: HallButtonId) {
    this.save = commitHallAction(cocosStorage(), this.save, id, this.now());
    // Follow phase after drum / settle so first-day path stays obvious.
    if (id === "drum" || id === "settle") {
      this.selectedTab = this.save.phase;
    }
    this.refresh();
  }

  private refresh() {
    const viewModel = buildHallView(this.save, this.selectedTab, this.now());
    if (this.topLabel) {
      const d = viewModel.dims;
      this.topLabel.string =
        `历史模拟 · 第${viewModel.dayIndex}日 · ${viewModel.phaseLabel} · 行动点 ${viewModel.ap}/8\n` +
        `民心 ${d.minxin}  完粮 ${d.wanliang}  积案 ${d.jian}  清誉 ${d.qingyu}\n` +
        `家资 ${viewModel.jiazi}  状匣 ${viewModel.slips}`;
    }
    if (this.todoLabel) {
      this.todoLabel.string = `待办：${viewModel.todo}`;
    }
    for (let i = 0; i < this.tabLabels.length; i++) {
      const tab = viewModel.tabs[i]!;
      const label = this.tabLabels[i]!;
      const active = tab.id === viewModel.selectedTab;
      label.string = active ? `【${tab.label}】` : tab.label;
    }
    this.rebuildActions(viewModel.buttons);
  }

  private rebuildActions(
    buttons: { id: HallButtonId; label: string; enabled: boolean }[],
  ) {
    if (!this.actionRoot) return;
    this.actionRoot.removeAllChildren();
    const startY = 280;
    for (let i = 0; i < buttons.length; i++) {
      const b = buttons[i]!;
      const btn = this.makeButton(b.label, this.actionRoot, DESIGN_W - 80, BTN_H);
      btn.node.setPosition(0, startY - i * (BTN_H + BTN_GAP), 0);
      btn.interactable = b.enabled;
      const label = btn.node.getChildByName("Label")!.getComponent(Label)!;
      label.color = b.enabled
        ? new Color(255, 248, 230, 255)
        : new Color(140, 130, 118, 255);
      const id = b.id;
      if (b.enabled) {
        btn.node.on(Button.EventType.CLICK, () => this.onAction(id), this);
      }
    }
  }

  private makeLabel(name: string, parent: Node, fontSize: number): Label {
    const node = new Node(name);
    node.layer = Layers.Enum.UI_2D;
    node.addComponent(UITransform).setContentSize(DESIGN_W - 40, 40);
    const label = node.addComponent(Label);
    label.string = "";
    label.fontSize = fontSize;
    label.lineHeight = fontSize + 6;
    label.horizontalAlign = Label.HorizontalAlign.CENTER;
    label.verticalAlign = Label.VerticalAlign.CENTER;
    label.color = new Color(240, 236, 228, 255);
    parent.addChild(node);
    return label;
  }

  private makeButton(
    text: string,
    parent: Node,
    width: number,
    height: number,
  ): Button {
    const node = new Node(`Btn_${text}`);
    node.layer = Layers.Enum.UI_2D;
    node.addComponent(UITransform).setContentSize(width, height);
    const button = node.addComponent(Button);
    button.transition = Button.Transition.SCALE;
    button.zoomScale = 0.96;

    const labelNode = new Node("Label");
    labelNode.layer = Layers.Enum.UI_2D;
    labelNode.addComponent(UITransform).setContentSize(width, height);
    const label = labelNode.addComponent(Label);
    label.string = text;
    label.fontSize = 22;
    label.lineHeight = 28;
    label.horizontalAlign = Label.HorizontalAlign.CENTER;
    label.verticalAlign = Label.VerticalAlign.CENTER;
    label.color = new Color(255, 248, 230, 255);
    node.addChild(labelNode);
    parent.addChild(node);
    return button;
  }
}
