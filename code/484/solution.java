class Solver {
    static long subtotal(long n, int[] primes, int start) {
        long total = n; // empty product
        for (int i = start; i < primes.length; i++) {
            long p = primes[i], power = p*p;
            if (power > n) break;
            long previous = 1;
            for (int e = 2; ; e++) {
                long rest = n/power;
                long current = e%p == 0 ? power : power/p;
                if (current > previous)
                    total += (current-previous)*subtotal(rest, primes, i+1);
                if (rest < p) break;
                power *= p;
                previous = current;
            }
        }
        return total;
    }

    static long solve(long n) {
        int limit = (int)Math.sqrt(n);
        boolean[] composite = new boolean[limit+1];
        int[] primes = new int[limit/10+1];
        int count = 0;
        for (int p = 2; p <= limit; p++) {
            if (composite[p]) continue;
            if (count == primes.length) primes = java.util.Arrays.copyOf(primes, 2*count);
            primes[count++] = p;
            if (p <= limit/p)
                for (int j = p*p; j <= limit; j += p) composite[j] = true;
        }
        return subtotal(n, java.util.Arrays.copyOf(primes, count), 0)-1;
    }

    public static void main(String[] args) {
        System.out.println(solve(5000000000000000L));
    }
}
