// The words that the HUD shows to the player, all in one place so that they can be translated: no
// other file of the HUD holds a word of a language. The keys are the ones of the statistics and
// realms of the HUD.
export const HUD_LABELS = {
  stats: {
    'physical-attack': 'Công vật lý',
    'magic-attack': 'Pháp công',
    'physical-defense': 'Thủ vật lý',
    'magic-defense': 'Hộ thân',
    'critical-rate': 'Bạo kích',
    'critical-damage': 'Sát thương bạo kích',
    accuracy: 'Chính xác',
    dodge: 'Né tránh',
    speed: 'Tốc độ',
    sight: 'Tầm nhìn',
    enlightenment: 'Ngộ tính',
    luck: 'Khí vận',
  },
  realms: ['Phàm nhân', 'Luyện Khí', 'Trúc Cơ', 'Kim Đan', 'Nguyên Anh', 'Hóa Thần'],
  health: 'Máu',
  energy: 'Mana',
  level: 'Cấp',
  hideStats: 'Ẩn chỉ số',
  showStats: 'Hiện chỉ số',
  experience: 'Kinh nghiệm',
  spiritualQi: 'Linh khí',
} as const;
