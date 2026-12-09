// levels.js — cấu hình tập trung cho hệ 6 cấp độ Sudoku.com (màu token, SVG, mô tả).

export const LEVELS = [
  {
    id: 'easy',
    label: 'Dễ',
    sub: 'Khởi động nhẹ nhàng',
    tech: 'Naked / Hidden Single',
    icon: 'lv-easy',
    stars: 1,
    masteryTarget: 10,
  },
  {
    id: 'medium',
    label: 'Trung bình',
    sub: 'Cân bằng và thư giãn',
    tech: 'Single + Locked Candidates',
    icon: 'lv-medium',
    stars: 2,
    masteryTarget: 10,
  },
  {
    id: 'hard',
    label: 'Khó',
    sub: 'Thử thách tư duy',
    tech: 'Naked / Hidden Pair & Triple',
    icon: 'lv-hard',
    stars: 3,
    masteryTarget: 10,
  },
  {
    id: 'expert',
    label: 'Chuyên gia',
    sub: 'Cần bút nháp đều tay',
    tech: 'X-Wing, Swordfish, Quad',
    icon: 'lv-expert',
    stars: 4,
    masteryTarget: 10,
  },
  {
    id: 'master',
    label: 'Bậc thầy',
    sub: 'Dành cho cao thủ',
    tech: 'XY/XYZ-Wing, UR, Jellyfish',
    icon: 'lv-master',
    stars: 5,
    masteryTarget: 5,
  },
  {
    id: 'extreme',
    label: 'Cực khó',
    sub: 'Giới hạn của suy luận',
    tech: 'X-Chain, AIC, Forcing Chain',
    icon: 'lv-extreme',
    stars: 6,
    masteryTarget: 5,
  },
];

export function getLevelMeta(id) {
  return LEVELS.find((l) => l.id === id) || LEVELS[0];
}

export function getLevelLabel(id) {
  return getLevelMeta(id).label;
}

