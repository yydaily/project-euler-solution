class Solver {
    static long iterations(int target) {
        int limit = 128;
        int[] spf;
        while (true) {
            spf = new int[limit + 1];
            for (int i = 2; i <= limit; ++i)
                spf[i] = i;
            int primes = 0;
            for (int p = 2; p <= limit; ++p) {
                if (spf[p] != p)
                    continue;
                ++primes;
                if (p <= limit / p)
                    for (int j = p * p; j <= limit; j += p)
                        if (spf[j] == j)
                            spf[j] = p;
            }
            if (primes >= target)
                break;
            limit *= 2;
        }

        int[] tau = new int[limit + 1];
        tau[1] = 1;
        long divisorSum = 1, total = 0;
        for (int n = 2; n <= limit; ++n) {
            int p = spf[n], last = n / p;
            // Sum of floor(n/d) for d=1..n equals the prefix sum of divisor counts.
            int m = last, choices = 2;
            while (m % p == 0) {
                m /= p;
                ++choices;
            }
            tau[n] = choices * tau[m];
            divisorSum += tau[n];
            // Setup, failed divisors, successful divisor, leftover factors of 7.
            total += 3 * n - 1 + (n - 1 - last) * (6L * n + 2) + 4 * n + 2 + last - 1;
            if (last == 1) {
                total += 2 * (divisorSum - 1);
                if (--target == 0) return total;
            } else {
                // Count the layers of floor(n/d), whose maximum is p.
                total += 2 * (p - 1);
                for (int j = 2; j <= p; ++j) total += 2 * (n / j);
            }
        }
        throw new IllegalStateException("Insufficient primes");
    }

    public static void main(String[] args) {
        System.out.println(iterations(10001));
    }
}
