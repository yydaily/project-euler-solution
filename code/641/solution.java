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
        int[] mu = new int[LIMIT+1], positive = new int[LIMIT+1];
        java.util.Arrays.fill(mu, 1);
        boolean[] composite = new boolean[LIMIT+1];
        for (int p = 2; p <= LIMIT; ++p) {
            if (composite[p]) continue;
            for (int j = p; j <= LIMIT; j += p) {
                composite[j] = true;
                mu[j] = -mu[j];
            }
            if (p <= LIMIT/p)
                for (int j = p*p; j <= LIMIT; j += p*p) mu[j] = 0;
        }
        for (int i = 1; i <= LIMIT; ++i) {
            prefix[i] = prefix[i-1]+mu[i];
            positive[i] = positive[i-1]+(mu[i] == 1 ? 1 : 0);
        }
        long total = 0;
        for (long a = 1; a*a*a <= bound; ++a) {
            long x = root(bound/(a*a*a));
            if (x <= LIMIT) total += positive[(int)x];
            else {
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
