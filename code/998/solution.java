import java.util.*;
class Solver {
    static class Edge {
        final long p, h;

        Edge(long p, long h) {
            this.p = p;
            this.h = h;
        }
    }

    static int gcd(int a, int b) {
        return b == 0 ? a : gcd(b, a % b);
    }

    static List<Long> key(long a, long b, long c) {
        List<Long> sides = Arrays.asList(a, b, c);
        Collections.sort(sides);
        return sides;
    }

    static long solve(int n) {
        List<List<Edge>> rows = new ArrayList<>(n+1);
        for (int i = 0; i <= n; ++i) rows.add(new ArrayList<>());
        for (int m = 2; m*m <= 2*n; ++m) {
            for (int t = 1 + m%2; t < m; t += 2) {
                if (gcd(m, t) != 1) continue;
                int x = m*m-t*t, y = 2*m*t;
                int side = Math.max(x, y), off = Math.min(x, y);
                for (int d = 1; d*side <= n; ++d) {
                    rows.get(d*side).add(new Edge(d*off, d*(m*m+t*t)));
                }
            }
        }
        long total = 0;
        for (int size = 1; size <= n; ++size) {
            List<Edge> row = rows.get(size);
            if (row.isEmpty()) continue;
            long s = size;
            row.add(new Edge(0, s));
            Set<List<Long>> seen = new HashSet<>();
            for (int i = 0; i < row.size(); ++i) {
                long p = row.get(i).p, a = row.get(i).h;
                for (int j = 0; j <= i; ++j) {
                    long q = row.get(j).p, b = row.get(j).h;
                    boolean blocked = p*q + s*(p+q) >= s*s;
                    if (blocked && p+q <= s) seen.add(key(a, b, p+q));

                    // Test both endpoints of the open interval of rotations.
                    long x = (s-p)*(s-p), y = (s-q)*(s-q);
                    if (!blocked && ((p > 0 && x < 2*s*q) || (q > 0 && y < 2*s*p))) continue;
                    long r = (long)Math.sqrt(x+y);
                    if (r*r == x+y) seen.add(key(a, b, r));
                }
            }
            for (List<Long> sides : seen) total += sides.get(0) + sides.get(1) + sides.get(2);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
