package com.ridgeline.plugins;

import android.content.Context;
import android.hardware.Sensor;
import android.hardware.SensorEvent;
import android.hardware.SensorEventListener;
import android.hardware.SensorManager;

/** Native sensor adapter reference. Register it as a Capacitor plugin in the Android host app. */
public final class GyroTiltSteerPlugin implements SensorEventListener {
  private final SensorManager sensors;
  private final Sensor rotation;
  private float centerX;
  private float centerY;
  private volatile float lean;
  public GyroTiltSteerPlugin(Context context) {
    sensors=(SensorManager)context.getSystemService(Context.SENSOR_SERVICE);
    rotation=sensors.getDefaultSensor(Sensor.TYPE_GAME_ROTATION_VECTOR);
  }
  public boolean start() { return rotation!=null && sensors.registerListener(this,rotation,SensorManager.SENSOR_DELAY_GAME); }
  public void calibrate() { centerX=lean; }
  public float getLean() { return Math.max(-1f,Math.min(1f,lean-centerX)); }
  @Override public void onSensorChanged(SensorEvent event) { if(event.sensor.getType()==Sensor.TYPE_GAME_ROTATION_VECTOR) lean=event.values[0]; }
  @Override public void onAccuracyChanged(Sensor sensor,int accuracy) { }
  public void stop() { sensors.unregisterListener(this); }
}