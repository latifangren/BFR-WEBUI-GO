package org.bfr.textinject;

import android.content.ClipData;
import android.os.IBinder;
import android.os.SystemClock;
import android.view.InputDevice;
import android.view.KeyCharacterMap;
import android.view.KeyEvent;

import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.util.Base64;

/**
 * Injects arbitrary Unicode text into the focused field.
 *
 * <p>Android's shell {@code input text} command only supports ASCII: characters
 * outside the virtual keyboard map (Vietnamese diacritics, CJK, emoji, ...)
 * are silently dropped, which makes IME composition on the PC side look like
 * it deletes text (the IME sends Backspace + the composed character, and only
 * the Backspace lands).
 *
 * <p>Strategy, mirroring scrcpy's injectText:
 * <ol>
 *   <li>Try KeyCharacterMap events for the text and inject them directly.</li>
 *   <li>Otherwise put the text on the clipboard and inject KEYCODE_PASTE,
 *       restoring the previous clipboard content afterwards.</li>
 * </ol>
 *
 * <p>Usage: {@code CLASSPATH=text_inject.dex app_process / org.bfr.textinject.TextInject <base64-utf8>}
 * Text is base64-encoded by the caller so shell quoting can never corrupt it.
 * Hidden APIs are reached by reflection so this compiles against the public SDK.
 */
public final class TextInject {
    private TextInject() {}

    public static void main(String[] args) {
        if (args.length < 1 || args[0].isEmpty()) {
            System.err.println("usage: TextInject <base64-utf8-text>");
            System.exit(2);
        }
        String text = new String(Base64.getDecoder().decode(args[0]), StandardCharsets.UTF_8);
        if (text.isEmpty()) {
            return;
        }
        try {
            if (injectViaKeyCharacterMap(text)) {
                return;
            }
            injectViaClipboardPaste(text);
        } catch (Throwable t) {
            System.err.println("TextInject failed: " + t);
            System.exit(1);
        }
    }

    private static boolean injectViaKeyCharacterMap(String text) throws Exception {
        KeyCharacterMap map = KeyCharacterMap.load(KeyCharacterMap.VIRTUAL_KEYBOARD);
        KeyEvent[] events = map.getEvents(text.toCharArray());
        if (events == null || events.length == 0) {
            return false;
        }
        for (KeyEvent event : events) {
            injectInputEvent(event);
        }
        return true;
    }

    private static void injectViaClipboardPaste(String text) throws Exception {
        Object clipboard = clipboardService();
        Object previous = null;
        try {
            previous = callClipboard(clipboard, "getPrimaryClip");
        } catch (Throwable ignored) {
            // Restoring is best-effort; pasting is the point.
        }
        setPrimaryClip(clipboard, ClipData.newPlainText("bfr-text", text));
        long now = SystemClock.uptimeMillis();
        injectInputEvent(new KeyEvent(now, now, KeyEvent.ACTION_DOWN, KeyEvent.KEYCODE_PASTE, 0));
        injectInputEvent(new KeyEvent(now, now, KeyEvent.ACTION_UP, KeyEvent.KEYCODE_PASTE, 0));
        if (previous instanceof ClipData) {
            // Give the target app a moment to read the clip before restoring.
            Thread.sleep(300);
            try {
                setPrimaryClip(clipboard, (ClipData) previous);
            } catch (Throwable ignored) {
            }
        }
    }

    private static Object clipboardService() throws Exception {
        Class<?> serviceManager = Class.forName("android.os.ServiceManager");
        Method getService = serviceManager.getMethod("getService", String.class);
        IBinder binder = (IBinder) getService.invoke(null, "clipboard");
        if (binder == null) {
            throw new IllegalStateException("clipboard service unavailable");
        }
        Class<?> stub = Class.forName("android.content.IClipboard$Stub");
        Method asInterface = stub.getMethod("asInterface", IBinder.class);
        return asInterface.invoke(null, binder);
    }

    // IClipboard.setPrimaryClip signature grew across Android versions
    // (ClipData, String, int) -> (ClipData, String, String, int); try both.
    private static void setPrimaryClip(Object clipboard, ClipData clip) throws Exception {
        try {
            Method m = clipboard.getClass().getMethod(
                    "setPrimaryClip", ClipData.class, String.class, String.class, int.class);
            m.invoke(clipboard, clip, "com.android.shell", null, 0);
            return;
        } catch (NoSuchMethodException ignored) {
        }
        Method m = clipboard.getClass().getMethod(
                "setPrimaryClip", ClipData.class, String.class, int.class);
        m.invoke(clipboard, clip, "com.android.shell", 0);
    }

    private static Object callClipboard(Object clipboard, String name) throws Exception {
        try {
            Method m = clipboard.getClass().getMethod(name, String.class, String.class, int.class);
            return m.invoke(clipboard, "com.android.shell", null, 0);
        } catch (NoSuchMethodException ignored) {
        }
        Method m = clipboard.getClass().getMethod(name, String.class, int.class);
        return m.invoke(clipboard, "com.android.shell", 0);
    }

    private static void injectInputEvent(KeyEvent event) throws Exception {
        event.setSource(InputDevice.SOURCE_KEYBOARD);
        Class<?> serviceManager = Class.forName("android.os.ServiceManager");
        Method getService = serviceManager.getMethod("getService", String.class);
        IBinder binder = (IBinder) getService.invoke(null, "input");
        Class<?> stub = Class.forName("android.hardware.input.IInputManager$Stub");
        Object inputManager = stub.getMethod("asInterface", IBinder.class).invoke(null, binder);
        // INJECT_INPUT_EVENT_MODE_WAIT_FOR_FINISH = 2
        Method inject = inputManager.getClass().getMethod(
                "injectInputEvent", android.view.InputEvent.class, int.class);
        Object ok = inject.invoke(inputManager, event, 2);
        if (Boolean.FALSE.equals(ok)) {
            throw new IllegalStateException("injectInputEvent returned false");
        }
    }
}
