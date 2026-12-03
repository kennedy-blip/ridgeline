#version 300 es
precision highp float;
in vec3 vWorldPosition;
in vec3 vNormal;
out vec4 fragColor;
uniform vec3 uSunColor;
uniform float uTime;
void main(){vec3 n=normalize(vNormal);float slope=1.0-max(n.y,0.0);float light=max(dot(n,normalize(vec3(-.4,.8,.3))),0.0);vec3 dirt=mix(vec3(.29,.23,.15),vec3(.39,.34,.25),smoothstep(.15,.75,slope));float grain=fract(sin(dot(vWorldPosition.xz,vec2(12.9898,78.233)))*43758.5453);dirt*=.94+grain*.1;vec3 color=dirt*(.35+light*.8)*uSunColor;float fog=1.0-exp(-length(vWorldPosition)*.002);color=mix(color,vec3(.58,.49,.4),fog);fragColor=vec4(color,1.0);}