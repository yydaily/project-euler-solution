class Solver {
    // Sum multiples of d in (low, high].
    static long multiples(long d, long low, long high) {
        long first = low / d + 1;
        long last = high / d;
        return d * ((first + last) * (last - first + 1) / 2);
    }

    static long solve(long limit) {
        // Bertrand's postulate guarantees a prime beyond sqrt(limit) in this sieve.
        int bound = 2 * (int) Math.sqrt(limit);
        boolean[] composite = new boolean[bound + 1];
        for (int p = 2; p * p <= bound; ++p) {
            if (composite[p]) continue;
            for (int j = p * p; j <= bound; j += p) composite[j] = true;
        }

        long total = 0, p = 2;
        for (int i = 3; i <= bound; i += 2) {
            if (composite[i]) continue;
            long q = i;
            long low = p * p;
            long high = Math.min(limit, q * q - 1);
            total += multiples(p, low, high) + multiples(q, low, high);
            if (p * q <= high) total -= 2 * p * q;
            if (q * q > limit) break;
            p = q;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(999_966_663_333L));
    }
}
