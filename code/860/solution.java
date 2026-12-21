class Solver {
    static final long mod = 989898989;

    static long inverse(long x) {
        long result = 1;
        for (long e = mod-2; e > 0; e /= 2) {
            if (e%2 == 1) result = result*x%mod;
            x = x*x%mod;
        }
        return result;
    }

    static long solve(int n) {
        long[] fact = new long[n+1], inv = new long[n+1], choose = new long[n+1];
        fact[0] = 1;
        for (int i = 1; i <= n; ++i) fact[i] = fact[i-1]*i%mod;
        inv[n] = inverse(fact[n]);
        for (int i = n; i >= 1; --i) inv[i-1] = inv[i]*i%mod;
        for (int i = 0; i <= n; ++i) choose[i] = fact[n]*inv[i]%mod*inv[n-i]%mod;

        // Extract x^(4n) from (1+x^5)^n (1+x^3)^n.
        long total = 0;
        for (int i = 0; 5*i <= 4*n; ++i) {
            int rest = 4*n-5*i;
            if (rest%3 == 0 && rest <= 3*n)
                total = (total+choose[i]*choose[rest/3])%mod;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(9898));
    }
}
