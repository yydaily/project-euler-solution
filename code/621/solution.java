class Solver {
    static long triples(long n) {
        // For each odd x, count ordered positive (y,z) by the two-square theorem.
        int limit = (int)Math.sqrt(n/2);
        boolean[] composite = new boolean[limit+1];
        int[] primes = new int[limit/2+1];
        int count = 0;
        for (int p = 3; p <= limit; p += 2) {
            if (composite[p]) continue;
            primes[count++] = p;
            if (p <= limit/p)
                for (int j = p*p; j <= limit; j += 2*p) composite[j] = true;
        }

        long total = 0;
        for (long x = 1; x*x < n; x += 2) {
            long t = (n-x*x)/2, ways = 1;
            for (int j = 0; j < count; j++) {
                int p = primes[j];
                if ((long)p*p > t) break;
                if (t%p != 0) continue;
                int e = 0;
                do {
                    t /= p;
                    e++;
                } while (t%p == 0);
                if (p%4 == 1) ways *= e+1;
                else if (e%2 != 0) {
                    ways = 0;
                    break;
                }
            }
            if (t > 1) ways *= t%4 == 1 ? 2 : 0;
            total += ways;
        }
        return total;
    }

    static long solve(long n) {
        long m = 8*n+3;
        int k = 0;
        while (m%9 == 0) {
            m /= 9;
            ++k;
        }
        long count = triples(m);
        // Lift solutions with at least one coordinate prime to 3.
        long primitive = count * (m%3 == 0 ? 3 : (m%3 == 1 ? 4 : 2));
        for (int i = 0; i < k; ++i) {
            count += primitive;
            primitive *= 3;
        }
        return count;
    }

    public static void main(String[] args) {
        System.out.println(solve(17526000000000L));
    }
}
