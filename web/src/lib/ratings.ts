// The business's ratings (docs/spec/mobile-app-look.md, "Ratings"): the words
// of the phone app's page (mobile/lib/chat/ratings_page.dart), GET /v1/ratings.
import { starsWords } from "./orderCard";

/** A rating as its business sees it: the name only with words, never the order. */
export type BusinessRating = {
  id: string;
  stars: number;
  items: { name: string; stars: number }[];
  words?: string;
  name?: string;
  date: string;
  review?: "pending" | "kept" | "removed";
};

export type Ratings = { rating_avg?: number; rating_count: number; ratings: BusinessRating[] };

/** Why a business reports a rating; the words are what Taskiem reads. */
export const RATING_REPORT_REASONS = ["Abusive or hateful words", "Not about this order", "Personal details in it", "Spam or fake", "Something else"] as const;

export const ratingsWords = (n: number) => (n === 1 ? "1 rating" : `${n} ratings`);

/** The average, as the phone app says it: "4.5", "5". */
export const avgWords = (n: number) => String(Math.round(n * 10) / 10);

/** What was rated: "Jollof rice 5 stars · Chapman 4 stars". */
export const itemsRated = (items: BusinessRating["items"]) => items.map((i) => `${i.name} ${starsWords(i.stars)}`).join(" · ");

/** What came of a report. */
export function reviewWords(review: BusinessRating["review"]): string {
  switch (review) {
    case "pending":
      return "Hidden while Taskiem looks at it";
    case "kept":
      return "Taskiem kept it";
    case "removed":
      return "Removed by Taskiem";
    default:
      return "";
  }
}
