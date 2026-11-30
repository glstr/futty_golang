import { _decorator } from "cc";
import { Hall } from "./ui/Hall";

const { ccclass } = _decorator;

/**
 * Scene entry kept for the existing HelloWorld script UUID on main.scene.
 * Playable 大堂 UI lives in Hall; this subclass only preserves the entry hook.
 */
@ccclass("HelloWorld")
export class HelloWorld extends Hall {}
