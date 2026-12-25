import type { PostCategory } from "../enum_type/PostCategory";

export interface PostRequestDTO {
  title: string;
  slug: string;
  thumbnailUrl: string;
  summary: string;
  content: string;
  category: PostCategory;
  authorId: number;
  viewCount: number;
  isPublished: boolean;
}
