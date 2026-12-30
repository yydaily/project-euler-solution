class Solver {
    static long subtotal(long n, int[] primes, int start) {
        long total = n; // empty product
        for (int i = start; i < primes.length; i++) {
            long p = primes[i], power = p*p;
            if (power > n) break;
            // If even p cubed is too large, only p squared can contribute.
            long rest = n/power;
            if (rest < p) {
                total += (p == 2 ? 3 : p-1)*rest;
                continue;
            }
            long previous = 1;
            for (int e = 2; ; e++) {
                long current = e%p == 0 ? power : power/p;
                if (current > previous)
                    total += (current-previous)*(rest < p*p ? rest : subtotal(rest, primes, i+1));
                if (rest < p) break;
                power *= p;
                rest = n/power;
                previous = current;
            }
        }
        return total;
    }

    static long solve(long n) {
        int limit = (int)Math.sqrt(n);
        boolean[] composite = new boolean[(limit+1)/2];
        int[] primes = new int[limit/10+1];
        int count = 0;
        if (limit >= 2) primes[count++] = 2;
        for (int p = 3; p <= limit; p += 2) {
            if (composite[p/2]) continue;
            if (count == primes.length) primes = java.util.Arrays.copyOf(primes, 2*count);
            primes[count++] = p;
            if (p <= limit/p)
                for (int j = p*p; j <= limit; j += 2*p) composite[j/2] = true;
        }
        return subtotal(n, java.util.Arrays.copyOf(primes, count), 0)-1;
    }

    public static void main(String[] args) {
        System.out.println(solve(5000000000000000L));
    }
}
