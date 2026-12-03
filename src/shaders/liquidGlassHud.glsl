#version 300 es
precision highp float;
in vec2 vUv;out vec4 fragColor;uniform sampler2D uScene;uniform float uTime;
void main(){vec4 scene=texture(uScene,vUv);float edge=smoothstep(0.0,.08,min(min(vUv.x,1.0-vUv.x),min(vUv.y,1.0-vUv.y)));vec3 tint=mix(vec3(.03,.07,.07),scene.rgb,.62);float sheen=.025*sin(vUv.y*22.0+uTime);fragColor=vec4(tint+sheen,scene.a*edge);}