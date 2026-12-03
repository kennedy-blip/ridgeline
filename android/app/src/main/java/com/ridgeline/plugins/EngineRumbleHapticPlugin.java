package com.ridgeline.plugins;

import android.content.Context;
import android.os.Build;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.os.VibratorManager;

/** Small haptic adapter; callers must respect device and user vibration settings. */
public final class EngineRumbleHapticPlugin {
  private final Vibrator vibrator;
  public EngineRumbleHapticPlugin(Context context) {
    if(Build.VERSION.SDK_INT>=31) vibrator=((VibratorManager)context.getSystemService(Context.VIBRATOR_MANAGER_SERVICE)).getDefaultVibrator();
    else vibrator=(Vibrator)context.getSystemService(Context.VIBRATOR_SERVICE);
  }
  public void pulse(int durationMs,int amplitude) {
    if(vibrator==null || !vibrator.hasVibrator()) return;
    int duration=Math.max(1,Math.min(250,durationMs));
    int strength=Math.max(1,Math.min(255,amplitude));
    if(Build.VERSION.SDK_INT>=26) vibrator.vibrate(VibrationEffect.createOneShot(duration,strength));
    else vibrator.vibrate(duration);
  }
  public void stop() { if(vibrator!=null) vibrator.cancel(); }
}