class Solver {
    static final long MOD = 1000000007;

    static long power(long x, long e) {
        long result = 1;
        for (; e > 0; e /= 2) {
            if (e % 2 == 1) result = result * x % MOD;
            x = x * x % MOD;
        }
        return result;
    }

    static long solve(int n) {
        int limit = n / 2;
        // mu[i] corresponds to 2*i+1. 2 marks unvisited entries.
        byte[] mu = new byte[(limit+1)/2 + 1];
        java.util.Arrays.fill(mu, (byte)2);
        mu[0] = 1;
        for (int p = 3; p <= limit; p += 2) {
            if (mu[p/2] != 2) continue;
            for (int j = p; j <= limit; j += 2*p)
                mu[j/2] = (byte)(mu[j/2] == 2 ? -1 : -mu[j/2]);
            if (p <= limit/p)
                for (int j = p*p; j <= limit; j += 2*p*p) mu[j/2] = 0;
        }

        long top = 1, bottom = 1, factorial = 1, h = 1;
        int k = 1;
        for (int right = limit; right > 0; ) {
            int q = n / right, left = n / (q+1);
            long pos = 1, neg = 1;
            int balance = 0;
            for (int d = left+1; d <= right; ++d) {
                int sign = d % 2 == 1 ? mu[d/2] : d % 4 == 2 ? -mu[d/4] : 0;
                if (sign == 1) {
                    pos = pos * d % MOD;
                    ++balance;
                } else if (sign == -1) {
                    neg = neg * d % MOD;
                    --balance;
                }
            }
            while (k < q) {
                factorial = factorial * k % MOD;
                h = h * factorial % MOD;
                ++k;
            }
            long e = (long)q * (q-1) / 2;
            top = top * power(pos, e) % MOD;
            bottom = bottom * power(neg, e) % MOD;
            if (balance > 0) top = top * power(h, balance) % MOD;
            if (balance < 0) bottom = bottom * power(h, -balance) % MOD;
            right = left;
        }
        return top * power(bottom, MOD-2) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
