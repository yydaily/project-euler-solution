class Solver {
    static final int FILTER = 7*13*19*31*37;
    static int[] spf = new int[1000001];

    // Enumerate divisors d=a+b of t=c^f for the sum of two cubes.
    static long cubes(long t, int c, int f, long d) {
        if (c == 1) {
            if (d*d*d <= t) return 0;
            long delta = 4*(t/d)-d*d;
            if (delta % 3 != 0) return 0;
            delta /= 3;
            long r = (long)Math.sqrt(delta);
            return r*r == delta && (d-r)%2 == 0 ? 1 : 0;
        }
        int p = spf[c], v = 0;
        while (c%p == 0) {
            c /= p;
            ++v;
        }
        long ans = 0;
        for (int j = 0; j <= v*f && d <= 1600000 && d*d*d < 4*t; ++j) {
            ans += cubes(t, c, f, d);
            d *= p;
        }
        return ans;
    }

    static long squares(int c, int f) {
        long ways = 1;
        while (c > 1) {
            int p = spf[c], v = 0;
            while (c%p == 0) {
                c /= p;
                ++v;
            }
            if (p%4 == 3 && v*f%2 == 1) return 0;
            if (p%4 == 1) ways *= 1+v*f;
        }
        return ways/2;
    }

    static long solve(long n) {
        int limit = 1;
        while ((long)(limit+1)*(limit+1)*(limit+1) <= n) ++limit;
        for (int i = 2; i <= limit; ++i) spf[i] = i;
        for (int p = 2; p*p <= limit; ++p)
            if (spf[p] == p)
                for (int j = p*p; j <= limit; j += p) spf[j] = p;

        // At most 10^6 cubes and at most 31623 bases per higher exponent.
        long[] targets = new long[limit + 56*31623];
        boolean[] possible = new boolean[FILTER];
        int count = 0;
        long ans = 0;
        for (int c = 2; c <= limit; ++c) {
            long t = (long)c*c*c;
            for (int f = 3; t <= n; ++f) {
                targets[count++] = t;
                possible[(int)(t % FILTER)] = true;
                ans += squares(c, f);
                if (f%3 != 0) ans += cubes(t, c, f, 1);
                if (t > n/c) break;
                t *= c;
            }
        }
        java.util.Arrays.sort(targets, 0, count);
        long[] powers = new long[31624];
        powers[1] = 1;
        for (int e = 4; e < 60; ++e) {
            for (int b = 2; ; ++b) {
                long v = 1;
                for (int j = 0; j < e; ++j) {
                    if (v > n/b) {
                        v = n+1;
                        break;
                    }
                    v *= b;
                }
                if (v >= n) break;
                powers[b] = v;
                for (int a = 1; a < b; ++a) {
                    long t = powers[a]+v;
                    if (t > n) break;
                    if (!possible[(int)(t % FILTER)]) continue;
                    int lo = 0, hi = count;
                    while (lo < hi) {
                        int mid = (lo+hi)/2;
                        if (targets[mid] < t) lo = mid+1;
                        else hi = mid;
                    }
                    while (lo < count && targets[lo++] == t) ++ans;
                }
            }
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
