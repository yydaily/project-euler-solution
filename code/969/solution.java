class Solver {
    static final long MOD = 1000000007;

    static long power(long a, long b) {
        long v = 1;
        a %= MOD;
        while (b > 0) {
            if (b%2 == 1) v = v*a % MOD;
            a = a*a % MOD;
            b /= 2;
        }
        return v;
    }

    static long solve(long n) {
        long[] stirling = new long[55], inv = new long[55];
        stirling[0] = 1;
        for (int j = 1; j < 55; ++j) inv[j] = power(j, MOD-2);
        long total = n%MOD, product = 1, invFact = 1;
        for (int k = 1; k < 54; ++k) {
            boolean prime = k > 1;
            for (int j = 2; j*j <= k; ++j)
                if (k%j == 0) prime = false;
            if (prime) {
                if (product > (n-k)/k) break;
                product *= k;
            }
            long count = (n-k)/product;
            if (count == 0) break;
            for (int j = k; j > 0; --j)
                stirling[j] = (j*stirling[j] + stirling[j-1]) % MOD;
            stirling[0] = 0;
            invFact = invFact*inv[k] % MOD;

            long falling = (count+1)%MOD, sum = 0;
            for (int j = 1; j <= k && j <= count; ++j) {
                falling = falling*((count+1-j)%MOD) % MOD;
                sum = (sum + stirling[j]*falling % MOD * inv[j+1]) % MOD;
            }
            long term = power(product,k)*sum % MOD * invFact % MOD;
            total = (total + (k%2 == 0 ? term : MOD-term)) % MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
