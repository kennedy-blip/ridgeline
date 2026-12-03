pub mod suspension_physics;
pub mod trick_scorer;

pub use suspension_physics::{Suspension, SuspensionConfig};
pub use trick_scorer::{TrickInput, TrickScore};

#[no_mangle]
pub extern "C" fn ridgeline_version() -> u32 { 38 }
