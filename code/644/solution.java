class Solver {
    static final long U = 10000000000000000L;
    static final long R = 14142135623730950L;

    static double gain(long x, double a, double b) {
        return x*(a/(x-U)+b/(x-R))/(2*U);
    }

    static double refine(long l, long r, double a, double b, double c, double d, double best) {
        if (gain(l, c, d) <= best+1e-11 || r-l <= 1) return best;
        long m = l+(r-l)/2;
        double t = (double)(m-l)/(r-l);
        double u = a+(c-a)*t, v = b+(d-b)*t;
        best = Math.max(best, gain(m, u, v));
        best = refine(l, m, a, b, u, v, best);
        return refine(m, r, u, v, c, d, best);
    }

    static class Jump {
        long pos;
        int now, old;
        Jump(long x, int g, int h) { pos = x; now = g; old = h; }
    }

    static double solve(int low, int high) {
        long limit = high*U;
        var grid = new java.util.ArrayList<Long>();
        for (long y = 0; y <= limit; y += R)
            for (long x = y; x <= limit; x += U) grid.add(x);
        grid.sort(null);
        var changes = new java.util.HashMap<Long,java.util.HashMap<Integer,Integer>>();
        var slope = new java.util.HashMap<Long,Integer>();
        var active = new java.util.HashMap<Integer,Integer>();
        var starts = new java.util.ArrayList<Jump>();
        int old = -1;
        for (long x : grid) {
            var delta = changes.remove(x);
            if (delta != null) delta.forEach((v, d) -> active.merge(v, d, Integer::sum));
            int g = 0;
            while (active.getOrDefault(g, 0) != 0) ++g;
            if (g == old) continue;
            starts.add(new Jump(x, g, old));
            for (Jump j : starts) {
                if (j.pos > limit-U-x) break;
                long sum = x+j.pos;
                // Add pairs of left endpoints, remove pairs of right endpoints.
                for (long step : new long[]{U,R}) {
                    var row = changes.computeIfAbsent(sum+step, k -> new java.util.HashMap<>());
                    row.merge(g^j.now, 1, Integer::sum);
                    if (j.old >= 0) row.merge(old^j.old, -1, Integer::sum);
                }
                int dot = (g == j.now ? 1 : 0) - (old == j.now ? 1 : 0)
                        - (g == j.old ? 1 : 0) + (j.old >= 0 && old == j.old ? 1 : 0);
                int change = dot*(x == j.pos ? 1 : 2);
                slope.merge(sum, change, Integer::sum);
            }
            old = g;
        }

        long a = 0, b = 0, last = 0;
        int da = 0, db = 0;
        double best = 0;
        for (long x : grid) {
            long c = a+da*(x-last), d = b+db*(x-last);
            if (x >= low*U) {
                best = Math.max(best, gain(x, c, d));
                if (last >= low*U) best = refine(last, x, a, b, c, d, best);
            }
            da += slope.getOrDefault(x-U, 0);
            db += slope.getOrDefault(x-R, 0);
            last = x;
            a = c;
            b = d;
        }
        return best;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(200, 500));
    }
}
