class Solver {
    static final int LIMIT = 1000000;
    static int[] prefix = new int[LIMIT+1];
    static java.util.Map<Long,Long> memo = new java.util.HashMap<>();

    static long mertens(long x) {
        if (x <= LIMIT) return prefix[(int)x];
        if (memo.containsKey(x)) return memo.get(x);
        long result = 1;
        for (long left = 2; left <= x; ) {
            long q = x/left, right = x/q;
            result -= (right-left+1)*mertens(q);
            left = right+1;
        }
        memo.put(x, result);
        return result;
    }

    static long root(long x) {
        long r = (long)Math.sqrt(x);
        while (r*r > x) --r;
        while ((r+1)*(r+1) <= x) ++r;
        return r;
    }

    static long solve(long bound) {
        byte[] mu = new byte[LIMIT+1];
        java.util.Arrays.fill(mu, (byte)1);
        int positive = 0, hi = LIMIT;
        boolean[] composite = new boolean[LIMIT+1];
        for (int p = 2; p <= LIMIT; ++p) {
            if (composite[p]) continue;
            for (int j = p; j <= LIMIT; j += p) {
                composite[j] = true;
                mu[j] = (byte)-mu[j];
            }
            if (p <= LIMIT/p)
                for (int j = p*p; j <= LIMIT; j += p*p) mu[j] = 0;
        }
        for (int i = 1; i <= LIMIT; ++i) {
            prefix[i] = prefix[i-1]+mu[i];
            if (mu[i] == 1) positive++;
        }
        long total = 0;
        for (long a = 1; a*a*a <= bound; ++a) {
            long x = root(bound/(a*a*a));
            if (x <= LIMIT) {
                // The requested upper bounds decrease with a.
                while (hi > x) if (mu[hi--] == 1) positive--;
                total += positive;
            } else {
                long free = 0;
                for (int d = 1; d*d <= x; ++d) free += mu[d]*(x/(d*d));
                total += (free+mertens(x))/2;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
