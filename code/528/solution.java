class Solver {
    static final long MOD = 1000000007;

    static long numerator(long n, int k, int b, long power, int used) {
        if (used == k || power >= n) {
            long product = 1;
            for (int i = 1; i <= k; ++i)
                product = product*((n+i)%MOD)%MOD;
            return product;
        }
        long next = power*b;
        return (numerator(n, k, b, next, used+1)
                - numerator(n-power-1, k, b, next, used+1))%MOD;
    }

    static long count(long n, int k, int b) {
        long factorial = 1, inverse = 1;
        for (int i = 1; i <= k; i++) factorial = factorial*i%MOD;
        for (long e = MOD-2; e > 0; e >>= 1) {
            if ((e&1) != 0) inverse = inverse*factorial%MOD;
            factorial = factorial*factorial%MOD;
        }
        return (numerator(n, k, b, b, 0)+MOD)*inverse%MOD;
    }

    static long solve() {
        long total = 0, n = 1;
        for (int k = 1; k <= 15; ++k) {
            n *= 10;
            if (k >= 10) total += count(n, k, k);
        }
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
