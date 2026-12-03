pub struct TrickInput { pub airtime: f32, pub rotation_degrees: f32, pub grab: bool, pub clean_landing: bool, pub combo: f32 }
pub struct TrickScore { pub points: u32, pub multiplier: f32 }
pub fn score(input: TrickInput) -> TrickScore {
    if !input.clean_landing { return TrickScore { points: 0, multiplier: 1.0 }; }
    let base = input.airtime.max(0.0) * 120.0 + input.rotation_degrees.abs() * 2.2 + if input.grab { 180.0 } else { 0.0 };
    let multiplier = input.combo.clamp(1.0, 5.0);
    TrickScore { points: (base * multiplier) as u32, multiplier }
}
