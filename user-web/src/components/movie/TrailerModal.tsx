import React from 'react';
import Modal from '../common/Modal';

interface TrailerModalProps {
  isOpen: boolean;
  onClose: () => void;
  trailerUrl?: string;
  title?: string;
}

const getSafeEmbedUrl = (url: string): string | null => {
  const ytMatch = url.match(/(?:youtube\.com\/watch\?v=|youtu\.be\/|youtube\.com\/embed\/)([\w-]+)/);
  if (ytMatch) return `https://www.youtube.com/embed/${ytMatch[1]}?autoplay=1`;
  const vimeoMatch = url.match(/(?:vimeo\.com\/(?:video\/)?)(\d+)/);
  if (vimeoMatch) return `https://player.vimeo.com/video/${vimeoMatch[1]}?autoplay=1`;
  try {
    const parsed = new URL(url);
    if (
      parsed.protocol === 'https:' &&
      (parsed.hostname === 'www.youtube.com' ||
        parsed.hostname === 'youtube.com' ||
        parsed.hostname === 'www.youtube-nocookie.com' ||
        parsed.hostname === 'player.vimeo.com')
    ) {
      return parsed.toString();
    }
  } catch {
    return null;
  }
  return null;
};

const TrailerModal: React.FC<TrailerModalProps> = ({ isOpen, onClose, trailerUrl, title }) => {
  const safeUrl = trailerUrl ? getSafeEmbedUrl(trailerUrl) : null;
  return (
    <Modal isOpen={isOpen} onClose={onClose} title={title ? `Trailer - ${title}` : 'Trailer'} size="xl">
      {safeUrl ? (
        <div className="aspect-video rounded-lg overflow-hidden bg-black">
          <iframe
            src={safeUrl}
            className="w-full h-full"
            allow="autoplay; fullscreen"
            sandbox="allow-scripts allow-same-origin allow-presentation"
            title={`Trailer ${title}`}
            allowFullScreen
          />
        </div>
      ) : (
        <div className="aspect-video flex items-center justify-center bg-dark-800 rounded-lg">
          <p className="text-dark-400">Không có trailer hợp lệ</p>
        </div>
      )}
    </Modal>
  );
};

export default TrailerModal;
