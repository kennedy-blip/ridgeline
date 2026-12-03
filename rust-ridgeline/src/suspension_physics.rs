#[derive(Clone, Copy)]
pub struct SuspensionConfig { pub spring: f32, pub damping: f32, pub travel: f32 }
pub struct Suspension { pub displacement: f32, pub velocity: f32, pub config: SuspensionConfig }
impl Suspension {
    pub fn new(config: SuspensionConfig) -> Self { Self { displacement: 0.0, velocity: 0.0, config } }
    pub fn step(&mut self, wheel_velocity: f32, chassis_velocity: f32, dt: f32) -> f32 {
        let relative = wheel_velocity - chassis_velocity;
        let force = -self.config.spring * self.displacement - self.config.damping * self.velocity;
        self.velocity += (force + relative) * dt;
        self.displacement = (self.displacement + self.velocity * dt).clamp(-self.config.travel, self.config.travel);
        force
    }
}
pub fn terrain_grip(surface: &str) -> f32 { match surface { "dirt" => 0.82, "gravel" => 0.68, "snow" => 0.36, "ice" => 0.18, _ => 0.7 } }
