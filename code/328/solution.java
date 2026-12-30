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
            // Certify the monotonicity used by the two binary searches.
            for (int i = 1; i < row.size(); ++i) {
                Entry a = row.get(i - 1), b = row.get(i);
                if (a.offset - a.width > b.offset - b.width)
                    throw new IllegalStateException("Non-monotone profile");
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
                // Right cost rises as width grows, while left cost falls.
                ArrayList<Entry> row = rows.get(h);
                int base = h * n;
                int lo = 0, end = row.size();
                while (lo < end) {
                    int mid = (lo + end) / 2;
                    Entry e = row.get(mid);
                    k = n - Math.min(e.width, last);
                    if (k + base + e.offset < left[k]) lo = mid + 1;
                    else end = mid;
                }
                if (lo > 0) {
                    k = n - Math.min(row.get(lo - 1).width, last);
                    lower = Math.min(lower, left[k]);
                }
                if (lo < row.size()) {
                    Entry e = row.get(lo);
                    lower = Math.min(lower, n - Math.min(e.width, last) + base + e.offset);
                }

                // For the upper bound, the right cost must cover shorter paths too.
                end = row.size();
                while (lo < end) {
                    int mid = (lo + end) / 2;
                    if (row.get(mid).offset < -n) lo = mid + 1;
                    else end = mid;
                }
                if (lo > 0) {
                    k = n - Math.min(row.get(lo - 1).width, last);
                    best = Math.min(best, Math.max(left[k], k + base - n));
                }
                if (lo < row.size()) {
                    Entry e = row.get(lo);
                    best = Math.min(best, n - Math.min(e.width, last) + base + e.offset);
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
