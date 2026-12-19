class Solver {
    static long triangle(long x) {
        x %= 1000000007;
        return x * (x + 1) / 2 % 1000000007;
    }

    static long divisorSum(long x) {
        long mod = 1000000007;
        long root = (long) Math.sqrt(x);
        long total = -root * triangle(root);
        for (long i = 1; i <= root; i++) {
            long q = x / i;
            total += i * q % mod + triangle(q);
        }
        return (total % mod + mod) % mod;
    }

    public static void main(String[] args) {
        long n = 100000000000000L;
        int bound = (int) Math.sqrt(n), cutoff = 1000000, mod = 1000000007;
        int[] mu = new int[bound + 1];
        mu[1] = 1;
        for (int i = 1; i <= bound; i++)
            if (mu[i] != 0)
                for (int j = i + i; j <= bound; j += i) mu[j] -= mu[i];

        int[] small = new int[cutoff + 1];
        for (int i = 1; i <= cutoff; i++)
            for (int j = i; j <= cutoff; j += i) small[j] += i;
        for (int i = 1; i <= cutoff; i++) small[i] = (small[i] + small[i - 1]) % mod;

        long total = -triangle(n);
        for (long d = 1; d <= bound; d++) {
            if (mu[(int) d] == 0) continue;
            long x = n / (d * d);
            long t = x <= cutoff ? small[(int) x] : divisorSum(x);
            total += mu[(int) d] * d * t % mod;
        }
        System.out.println((total % mod + mod) % mod);
    }
}
