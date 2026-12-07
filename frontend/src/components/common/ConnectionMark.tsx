import React from 'react';
import './ConnectionMark.css';

interface ConnectionMarkProps {
  connected: boolean;
  connecting: boolean;
  isActive: boolean;
}

/**
 * The dashboard uses the same canonical brand asset as the sidebar and title bar.
 * The mark represents confirmed backend status, never an optimistic connection.
 */
export const ConnectionMark: React.FC<ConnectionMarkProps> = React.memo(({
  connected, connecting, isActive,
}) => {
  const state = connecting ? 'working' : connected ? 'connected' : 'idle';

  return (
    <div className="splitix-connect-mark" data-state={state} data-active={isActive} aria-hidden="true">
      <span className="splitix-mark-glow" />
      <svg className="splitix-mark-rings" viewBox="0 0 192 192" fill="none">
        <circle cx="96" cy="96" r="89" className="splitix-mark-outer" />
        <circle cx="96" cy="96" r="79" className="splitix-mark-inner" />
        <g className="splitix-mark-orbit">
          <circle cx="96" cy="96" r="89" pathLength="100" stroke="#36F0BF" strokeWidth="2.5" strokeDasharray="19 81" strokeLinecap="round" />
          <circle cx="96" cy="96" r="89" pathLength="100" stroke="#A398FF" strokeWidth="2.5" strokeDasharray="19 81" strokeDashoffset="-50" strokeLinecap="round" />
        </g>
      </svg>
      <img className="splitix-mark-logo" src="/splitix-icon.svg" alt="" draggable={false} />
      <span className="splitix-mark-indicator" />
    </div>
  );
});
ConnectionMark.displayName = 'ConnectionMark';
