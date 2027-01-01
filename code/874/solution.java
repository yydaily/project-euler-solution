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
        int[] parts = new int[r];
        int used = 0;
        for (int i = 1; i <= r; ++i) {
            int single = best - primes[k-1-i];
            int split = single+1;
            for (int t = 0; t < used && 2*parts[t] <= i; ++t) {
                int j = parts[t];
                split = Math.min(split, loss[j]+loss[i-j]);
            }
            if (single < split) parts[used++] = i;
            loss[i] = Math.min(single, split);
        }
        return (long)n * best - loss[r];
    }

    public static void main(String[] args) {
        System.out.println(solve(7000));
    }
}
