import { _decorator, Component, Label } from 'cc';
const { ccclass, property } = _decorator;

@ccclass('HelloWorld')
export class HelloWorld extends Component {
    @property(Label)
    label: Label | null = null;

    start() {
        if (this.label) {
            this.label.string = 'Hello MiniGame';
        }
        console.log('Hello MiniGame');
    }
}
