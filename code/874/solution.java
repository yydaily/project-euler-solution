class Solver {
    static long solve(int k) {
        int[] primes = new int[k+1];
        int count = 0;
        for (int x = 2; count <= k; ++x) {
            boolean prime = true;
            for (int i = 0; i < count; ++i) {
                int p = primes[i];
                if (p*p > x) break;
                if (x % p == 0) {
                    prime = false;
                    break;
                }
            }
            if (prime) primes[count++] = x;
        }
        int n = primes[k], best = primes[k-1], r = (k - n % k) % k;
        int[] loss = new int[r+1];
        for (int i = 1; i <= r; ++i) {
            loss[i] = best - primes[k-1-i];
            for (int j = 1; j <= i/2; ++j)
                loss[i] = Math.min(loss[i], loss[j] + loss[i-j]);
        }
        return (long)n * best - loss[r];
    }

    public static void main(String[] args) {
        System.out.println(solve(7000));
    }
}
