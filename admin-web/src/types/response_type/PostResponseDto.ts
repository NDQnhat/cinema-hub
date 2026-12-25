import type { PostCategory } from "../enum_type/PostCategory";

export interface PostResponseDTO {
  id: number;
  title: string;
  slug: string;
  thumbnailUrl: string;
  summary: string;
  content: string;
  category: PostCategory;
  authorId: number;
  viewCount: number;
  isPublished: boolean;
  createdAt: string;
}
