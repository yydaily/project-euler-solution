class Solver {
    static long multiples(long n, long step) {
        long t = n/step;
        return step*(t*(t+1)/2);
    }

    static long exact(long n, long t, long p) {
        long value = multiples(n,t);
        if (t <= n/p) value -= multiples(n,t*p);
        return value;
    }

    static long inverse(long p) {
        long u = 4034, v = p, x = 1, y = 0;
        while (v != 0) {
            long next = x-u/v*y, rem = u%v;
            x = y;
            y = next;
            u = v;
            v = rem;
        }
        return (x+p)%p;
    }

    static long solve(long n) {
        int root = (int)Math.sqrt(n), size = (int)((n+1)/4034);
        boolean[] composite = new boolean[root+1];
        int[] next = new int[root+1];
        java.util.List<Long> powers = new java.util.ArrayList<>(), bases = new java.util.ArrayList<>();
        long total = 0;
        for (long p = 2; p <= root; ++p) {
            if (composite[(int)p]) continue;
            for (long i = p*p; i <= root; i += p) composite[(int)i] = true;
            // Sieve 4034*j-1 from p^2 onward so p itself survives.
            if (4034%p != 0) {
                long j = (p*p+4034)/4034;
                j += (inverse(p)-j%p+p)%p;
                next[(int)p] = (int)j;
            }
            long t = p, sigma = p+1;
            while (t <= n/p) {
                t *= p;
                sigma = (sigma+t)%2017;
                if (sigma != 0) continue;
                total += exact(n,t,p);
                if (t <= n/12101) {
                    powers.add(t);
                    bases.add(p);
                }
            }
        }
        // Keep the first unprocessed multiple of each prime between blocks.
        final int block = 1 << 20;
        boolean[] bad = new boolean[Math.min(block, size)];
        for (int lo = 1; lo <= size; lo += block) {
            int hi = Math.min(lo+block, size+1);
            java.util.Arrays.fill(bad, false);
            for (int p = 3; p <= root; p += 2) {
                int j = next[p];
                if (j == 0) continue;
                for (; j < hi; j += p) bad[j-lo] = true;
                next[p] = j;
            }
            for (int j = lo; j < hi; ++j) {
                if (bad[j-lo]) continue;
                long p = 4034L*j-1;
                total += exact(n,p,p);
                if (p <= n/12101) {
                    powers.add(p);
                    bases.add(p);
                }
            }
        }
        // 12101^3 exceeds n, so intersections of two powers suffice.
        for (int i = 0; i < powers.size(); ++i) {
            long t = powers.get(i), p = bases.get(i);
            for (int j = 0; j < i; ++j) {
                long u = powers.get(j), q = bases.get(j);
                if (p == q || t*u > n) continue;
                total -= exact(n,t*u,p);
                if (t*u <= n/q) total += exact(n,t*u*q,p);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000L));
    }
}
