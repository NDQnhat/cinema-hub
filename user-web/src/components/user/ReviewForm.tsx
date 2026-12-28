import React, { useState } from 'react';
import { Send, Star } from 'lucide-react';
import Button from '../common/Button';

interface ReviewFormProps {
  movieId: number;
  movieTitle?: string;
  onSubmit: (rating: number, comment: string) => Promise<void>;
  loading?: boolean;
}

const ReviewForm: React.FC<ReviewFormProps> = ({ movieId, movieTitle, onSubmit, loading }) => {
  const [rating, setRating] = useState(0);
  const [hovered, setHovered] = useState(0);
  const [comment, setComment] = useState('');
  const [error, setError] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!rating) { setError('Vui lòng chọn số sao'); return; }
    if (comment.trim().length < 10) { setError('Nhận xét phải có ít nhất 10 ký tự'); return; }
    if (comment.trim().length > 1000) { setError('Nhận xét không được quá 1000 ký tự'); return; }
    setError('');
    try {
      await onSubmit(rating, comment.trim());
    } catch {
      // Parent handles toast notification; avoid unhandled promise rejection.
    }
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-5" id={`review-form-${movieId}`}>
      {movieTitle && (
        <p className="text-dark-300 text-sm">Đánh giá phim: <span className="text-white font-semibold">{movieTitle}</span></p>
      )}

      {/* Star rating */}
      <div>
        <label className="block text-sm font-medium text-dark-200 mb-2">
          Số sao <span className="text-primary-400">*</span>
        </label>
        <div className="flex gap-2">
          {[1, 2, 3, 4, 5].map((star) => (
            <button
              key={star}
              type="button"
              onClick={() => setRating(star)}
              onMouseEnter={() => setHovered(star)}
              onMouseLeave={() => setHovered(0)}
              className="transition-transform hover:scale-110 focus:outline-none"
              aria-label={`${star} sao`}
            >
              <Star
                size={36}
                className={`transition-colors ${
                  star <= (hovered || rating) ? 'text-cinema-gold fill-current' : 'text-dark-600'
                }`}
                aria-hidden="true"
              />
            </button>
          ))}
          {rating > 0 && (
            <span className="ml-2 text-cinema-gold font-semibold self-center">
              {['', 'Tệ', 'Không hay', 'Bình thường', 'Hay', 'Xuất sắc'][rating]}
            </span>
          )}
        </div>
      </div>

      {/* Comment */}
      <div>
        <label className="block text-sm font-medium text-dark-200 mb-1.5">
          Nhận xét <span className="text-primary-400">*</span>
        </label>
        <textarea
          value={comment}
          onChange={(e) => setComment(e.target.value)}
          placeholder="Chia sẻ cảm nhận của bạn về bộ phim..."
          rows={5}
          maxLength={1000}
          className="w-full input-field resize-none"
          id="review-comment"
        />
        <div className="flex justify-between text-xs text-dark-500 mt-1">
          <span className={comment.length < 10 ? 'text-yellow-500' : 'text-dark-500'}>
            Tối thiểu 10 ký tự
          </span>
          <span>{comment.length}/1000</span>
        </div>
      </div>

      {error && <p className="text-red-400 text-sm">{error}</p>}

      <Button type="submit" variant="primary" fullWidth loading={loading} disabled={!rating || comment.length < 10} leftIcon={<Send size={16} aria-hidden="true" />}>
        Gửi đánh giá
      </Button>
    </form>
  );
};

export default ReviewForm;
