class Solver {
    static final long mod = 1111211113;

    static long solve(int n) {
        int bound = 160*n;
        int[] prime = new int[bound+1];
        for (int p = 2; p <= bound; ++p)
            if (prime[p] == 0)
                for (int j = p; j <= bound; j += p) prime[j] = p;
        long[] mu = new long[n+1], inv = new long[n+1], weight = new long[n+1];
        mu[1] = inv[1] = 1;
        for (int i = 2; i <= n; ++i) {
            int p = prime[i];
            mu[i] = i/p % p == 0 ? 0 : -mu[i/p];
            inv[i] = mod - mod/i * inv[(int)(mod%i)] % mod;
        }
        for (int i = 2; i <= n; ++i) mu[i] += mu[i-1];
        for (int i = 1; i <= n; ++i) weight[i] = mu[n/i];

        long total = 0;
        for (int s = 1; s <= bound; ++s) {
            int x = s, required = 1;
            while (x > 1) {
                int p = prime[x], power = 1;
                while (x % p == 0) {
                    x /= p;
                    power *= p;
                }
                if (p == 2) required *= power;
                else {
                    int count = 1;
                    while (power > 1) {
                        count += (power - power/p)/2;
                        power = power/p/p;
                    }
                    required *= count;
                }
            }
            if (required > n) continue;
            long ways = 1, subtotal = weight[required];
            for (int i = 1; i <= Math.min(s,n)-required; ++i) {
                ways = ways*(s-required-i+1) % mod * inv[i] % mod;
                subtotal += ways*weight[required+i];
            }
            total = (total + subtotal) % mod;
        }
        return (total + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
