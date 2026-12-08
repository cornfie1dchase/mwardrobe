import React from "react";

interface IconProps {
  size?: number;
  filled?: boolean;
}

const base = (size = 18): React.SVGProps<SVGSVGElement> => ({
  width: size,
  height: size,
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 1.65,
  strokeLinecap: "round",
  strokeLinejoin: "round",
});

export const IconHanger: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <path d="M12 6a2 2 0 1 0-2-2c0 1.2 2 1.8 2 3v2" />
    <path d="M12 9 3.6 15.2A1.5 1.5 0 0 0 4.5 18h15a1.5 1.5 0 0 0 .9-2.8L12 9Z" />
  </svg>
);

export const IconSparkle: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <path d="M12 3l2.2 5.8L20 11l-5.8 2.2L12 19l-2.2-5.8L4 11l5.8-2.2L12 3Z" />
    <path d="M19 3v3M20.5 4.5h-3" />
  </svg>
);

export const IconLookbook: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <rect x="4" y="3" width="16" height="18" rx="2" />
    <path d="M8 7h8M8 11h8M8 15h5" />
  </svg>
);

export const IconBody: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <circle cx="12" cy="5.5" r="2.2" />
    <path d="M7.5 10.5c1.5-.8 7.5-.8 9 0l-1.3 5.2 1 5.3h-2.4l-1.8-4.5-1.8 4.5H7.8l1-5.3-1.3-5.2Z" />
  </svg>
);

export const IconSettings: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <circle cx="12" cy="12" r="3" />
    <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h.01A1.65 1.65 0 0 0 10 3.09V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51h.01a1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v.01a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z" />
  </svg>
);

export const IconPlus: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <path d="M12 5v14M5 12h14" />
  </svg>
);

export const IconSearch: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <circle cx="11" cy="11" r="7" />
    <path d="m20 20-3.5-3.5" />
  </svg>
);

export const IconUpload: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <path d="M12 16V4M7.5 8.5 12 4l4.5 4.5" />
    <path d="M4 17v2a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-2" />
  </svg>
);

export const IconHeart: React.FC<IconProps> = ({ size, filled }) => (
  <svg {...base(size)} fill={filled ? "currentColor" : "none"}>
    <path d="M12 20.5s-7.5-4.7-9.2-9.2C1.6 8 3.6 5 6.8 5c1.9 0 3.4 1 4.2 2.3C11.8 6 13.3 5 15.2 5c3.2 0 5.2 3 4 6.3-1.7 4.5-9.2 9.2-9.2 9.2Z" />
  </svg>
);

export const IconTrash: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <path d="M4 7h16M9 7V4h6v3M7 7l1 13h8l1-13" />
  </svg>
);

export const IconEdit: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <path d="M15.5 4.5 19.5 8.5 8 20H4v-4L15.5 4.5Z" />
  </svg>
);

export const IconClose: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <path d="M6 6l12 12M18 6 6 18" />
  </svg>
);

export const IconCheck: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <path d="m5 12.5 4.5 4.5L19 7.5" />
  </svg>
);

export const IconPin: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <path d="m14 4 6 6-3 3-1.5-1.5L11 16l-1.5 4-3-3 4-1.5 4.5-4.5L13.5 9.5 14 4Z" />
  </svg>
);

export const IconRefresh: React.FC<IconProps> = ({ size }) => (
  <svg {...base(size)}>
    <path d="M20 11a8 8 0 1 0 2 5.3" />
    <path d="M20 4v7h-7" />
  </svg>
);

export const IconSun: React.FC<IconProps> = ({ size = 14 }) => (
  <svg {...base(size)}>
    <circle cx="12" cy="12" r="4" />
    <path d="M12 2.5v2M12 19.5v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2.5 12h2M19.5 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" />
  </svg>
);

export const IconMoon: React.FC<IconProps> = ({ size = 14 }) => (
  <svg {...base(size)}>
    <path d="M20.5 14.5A8.5 8.5 0 1 1 9.5 3.5a6.8 6.8 0 0 0 11 11Z" />
  </svg>
);

export const IconMonitor: React.FC<IconProps> = ({ size = 14 }) => (
  <svg {...base(size)}>
    <rect x="3" y="4" width="18" height="12" rx="2" />
    <path d="M8 20h8M12 16v4" />
  </svg>
);

export const IconBrandMark: React.FC<IconProps> = ({ size = 15 }) => (
  <svg {...base(size)} strokeWidth={1.9}>
    <path d="M12 6.2a1.7 1.7 0 1 0-1.7-1.7c0 .9 1.7 1.4 1.7 2.4v1" />
    <path d="M6.4 14.2H4.6a1.1 1.1 0 0 1-.6-2l8-4.4 8 4.4a1.1 1.1 0 0 1-.6 2h-1.8" />
    <path d="M8.4 18.5v-5.2L12 16.4l3.6-3.1v5.2" />
    <path d="M18.6 3.2v2.4M17.4 4.4h2.4" strokeWidth={1.6} />
  </svg>
);
