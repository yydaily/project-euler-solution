class Solver {
    static final long MOD = 1000000000;
    static java.util.Map<Long, Long> memo = new java.util.HashMap<>();


    static long roots(long n) {
        long r = (long)Math.sqrt(n);
        return r*(n+1)-r*(r+1)*(2*r+1)/6;
    }

    static long copies(long n) {
        long lo = 0, hi = 1;
        while (hi < n && hi+weight(hi) <= n) {
            lo = hi;
            hi *= 2;
        }
        while (hi-lo > 1) {
            long mid = (hi+lo)/2;
            if (mid+weight(mid) <= n) lo = mid;
            else hi = mid;
        }
        return lo;
    }

    static long weight(long n) {
        if (n <= 1) return n;
        if (memo.containsKey(n)) return memo.get(n);
        long k = copies(n);
        long value = roots(n-k)+weight(k);
        memo.put(n, value);
        return value;
    }

    static long solve(long n) {
        long total = 0;
        while (n > 0) {
            long k = copies(n);
            // Reduce modulo twice the modulus before dividing by two.
            long circled = (n-k)%(2*MOD);
            total = (total+circled*(circled+1)/2)%MOD;
            n = k;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(1000000000000000000L));
    }
}
