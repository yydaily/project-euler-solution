class Solver {
    // Bounds from the feasible exponent profiles.
    static final int LIMIT = 4000000, BASE_LIMIT = 100000;
    static int[] split = new int[1024], cost = new int[82];
    static int size = 0;

    static boolean fits(long x, int p, int e) {
        while (e-- > 0 && x > 0) x /= p;
        return x > 0;
    }

    static long search(long x, int i, int t) {
        if (t == 2) {
            int lo = i, hi = size;
            while (lo < hi) {
                int mid = (lo+hi)/2;
                if (split[mid] <= x) lo = mid+1;
                else hi = mid;
            }
            return lo-i;
        }

        long total = 0;
        for (; i < size; ++i) {
            int p = split[i];
            if (!fits(x, p, cost[t])) break;
            long rest = x/p;
            for (int d = 2; d <= t && rest > 0; ++d, rest /= p) {
                if (t%d != 0) continue;
                if (d == t) ++total;
                else if (fits(rest, p, cost[t/d])) total += search(rest, i+1, t/d);
            }
        }
        return total;
    }

    static long solve(long n, int r) {
        // Two is allowed in q and never belongs in split.
        boolean[] composite = new boolean[LIMIT/2+1], excluded = new boolean[317];
        size = 0;
        for (int p = 3; p <= LIMIT; p += 2) {
            if (composite[p/2]) continue;
            if (p <= LIMIT/p)
                for (int j = p*p; j <= LIMIT; j += 2*p) composite[j/2] = true;
            if (p%5 == 1 || p%5 == 4) {
                if (size == split.length) split = java.util.Arrays.copyOf(split, 2*size);
                split[size++] = p;
            }
            if (p%5 != 2 && p%5 != 3)
                for (int j = p; j <= 316; j += p) excluded[j] = true;
        }
        // Minimum exponent sum needed for the remaining divisor product.
        for (int t = 2; t <= 2*r+1; ++t) {
            cost[t] = t-1;
            for (int d = 2; d < t; ++d)
                if (t%d == 0) cost[t] = Math.min(cost[t], d-1+cost[t/d]);
        }
        long total = 0;
        for (int q = 1; q*q <= BASE_LIMIT; ++q) {
            if (excluded[q]) continue;
            for (int base = q*q; base <= BASE_LIMIT; base *= 5) {
                total += search(n/base, 0, 2*r);
                total += search(n/base, 0, 2*r+1);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000L, 40));
    }
}
