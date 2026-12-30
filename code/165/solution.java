import java.util.ArrayList;
import java.util.Arrays;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    record Segment(int x, int y, int a, int b) {}
    record Line(int u, int v, int offset) {}
    record Interval(int lo, int hi) {}

    static long seed = 290797;

    static int next() {
        seed = seed * seed % 50515093;
        return (int) (seed % 500);
    }

    static int gcd(int x, int y) {
        while (y != 0) {
            int r = x % y;
            x = y;
            y = r;
        }
        return Math.abs(x);
    }

    static boolean interior(int t, int det) {
        return (0 < t && t < det) || (det < t && t < 0);
    }

    static Segment segment(int lo, int hi) {
        return new Segment(lo / 500, lo % 500, hi / 500 - lo / 500, hi % 500 - lo % 500);
    }

    static List<Segment> segments() {
        // Ordering points by 500*x+y gives their order along each line.
        Map<Line, List<Interval>> groups = new HashMap<>();
        for (int i = 0; i < 5000; ++i) {
            int x = next(), y = next(), a = next() - x, b = next() - y;
            int p = x * 500 + y, q = (x + a) * 500 + y + b;
            if (p == q) continue;
            int g = p < q ? gcd(a, b) : -gcd(a, b);
            int u = a / g, v = b / g;
            Line key = new Line(u, v, u * y - v * x);
            groups.computeIfAbsent(key, k -> new ArrayList<>())
                  .add(new Interval(Math.min(p, q), Math.max(p, q)));
        }

        List<Segment> lines = new ArrayList<>();
        for (List<Interval> intervals : groups.values()) {
            intervals.sort(Comparator.comparingInt(Interval::lo));
            int lo = intervals.get(0).lo, hi = intervals.get(0).hi;
            for (int i = 1; i < intervals.size(); ++i) {
                Interval interval = intervals.get(i);
                if (interval.lo < hi) {  // Touching endpoints must stay excluded.
                    hi = Math.max(hi, interval.hi);
                } else {
                    lines.add(segment(lo, hi));
                    lo = interval.lo;
                    hi = interval.hi;
                }
            }
            lines.add(segment(lo, hi));
        }
        return lines;
    }

    public static void main(String[] args) {
        List<Segment> lines = segments();
        long[] hits = new long[lines.size()];
        int total = 0;
        for (int i = 0; i < lines.size(); ++i) {
            Segment current = lines.get(i);
            int x = current.x, y = current.y, a = current.a, b = current.b;
            int count = 0;
            for (int j = 0; j < i; ++j) {
                Segment line = lines.get(j);
                int c = line.a, d = line.b, det = a * d - b * c;
                int dx = line.x - x, dy = line.y - y;
                int t = dx * d - dy * c, s = dx * b - dy * a;
                if (!interior(t, det) || !interior(s, det)) continue;

                // Denominators below 2^19 separate unequal parameters by more than 2^-38.
                hits[count++] = t * (1L << 38) / det;
            }
            // A repeated parameter means two earlier segments already intersected there.
            Arrays.sort(hits, 0, count);
            for (int j = 0; j < count; ++j) {
                if (j > 0 && hits[j - 1] == hits[j]) continue;
                if (j + 1 < count && hits[j] == hits[j + 1]) continue;
                ++total;
            }
        }
        System.out.println(total);
    }
}
