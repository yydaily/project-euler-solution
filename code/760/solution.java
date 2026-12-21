class Solver {
    static final long MOD = 1000000007;

    static long triangle(long x) {
        if (x <= 0) return 0;
        x %= MOD;
        return x * (x+1) % MOD * ((MOD+1)/2) % MOD;
    }

    static long solve(long n) {
        long pairs = triangle(n+1), result = 0;
        for (long bit = 1; bit <= n; bit *= 2) {
            long q = n/(2*bit), r = n%(2*bit), d = bit % MOD;
            long partial = (triangle(r+1) + 2*MOD - 2*triangle(r+1-bit)) % MOD;
            long full = triangle(q) * d % MOD * d % MOD;
            long zero = (full + (q+1) % MOD * partial) % MOD;
            result = (result + 2*d*((pairs + MOD - zero) % MOD)) % MOD;
        }
        return result;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
