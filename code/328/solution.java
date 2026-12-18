import java.util.ArrayList;
import java.util.List;

class Solver {
    static class Entry {
        int width, offset;
        Entry(int width, int offset) {
            this.width = width;
            this.offset = offset;
        }
    }

    static ArrayList<ArrayList<Entry>> profiles(int limit) {
        ArrayList<ArrayList<Entry>> rows = new ArrayList<>();
        rows.add(new ArrayList<>(List.of(new Entry(1, 0))));
        rows.add(new ArrayList<>(List.of(new Entry(3, -1))));
        for (int h = 2; (1 << h) <= limit; ++h) {
            int half = 1 << (h - 1);
            ArrayList<Entry> row = new ArrayList<>();
            // Longest path on the left, then on the right. Drop dominated entries.
            for (int side = 0; side < 2; ++side) {
                for (Entry e : rows.get(h - 1)) {
                    int width = e.width + (side == 0 ? half : 2 * half);
                    int offset = e.offset - (side == 0 ? h * half - 1 : e.width);
                    while (!row.isEmpty() && row.get(row.size() - 1).offset >= offset) row.remove(row.size() - 1);
                    row.add(new Entry(width, offset));
                }
            }
            rows.add(row);
        }
        return rows;
    }

    static long solve(int limit) {
        ArrayList<ArrayList<Entry>> rows = profiles(limit);
        int[] left = new int[limit + 2];
        left[1] = 1;
        left[2] = 2;
        int previous = 0;
        long total = 0;
        for (int n = 2; n <= limit; ++n) {
            // Rotating the right child up rules out pivots below first.
            int first = 1, hi = n;
            while (first < hi) {
                int mid = (first + hi) / 2;
                if (left[mid] <= previous - n) first = mid + 1;
                else hi = mid;
            }
            int last = n - first;
            int best = previous + n - 1, lower = best;
            for (int h = rows.size() - 1; h >= 0; --h) {
                int size = 1 << h;
                if (size > last) continue;
                int s = Math.min(last, 2 * size - 1);
                int k = n - s;
                if (left[k] >= best) break;
                // Bound any right subtree taller than h.
                int extra = Math.max((h + 1) * (h + 2) / 2, s - size);
                lower = Math.min(lower, Math.max(left[k], (h + 2) * k + extra));
                for (Entry e : rows.get(h)) {
                    if (n - s + h * n + e.offset >= best) break;
                    k = n - Math.min(e.width, last);
                    if (left[k] < best) {
                        int bound = Math.max(left[k], k + h * n + e.offset);
                        lower = Math.min(lower, bound);
                        best = Math.min(best, Math.max(bound, k + (h - 1) * n));
                    }
                    if (e.width >= last) break;
                }
            }
            if (lower != best) throw new IllegalStateException("Unresolved search cost");
            left[n + 1] = n + 1 + best;
            previous = best;
            total += best;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(200000));
    }
}
