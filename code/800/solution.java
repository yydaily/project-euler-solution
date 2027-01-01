class Solver {
    static long solve(int base, int exponent) {
        double limit = exponent*Math.log(base);
        int bound = (int)(limit/Math.log(2))+1;
        boolean[] composite = new boolean[(bound+1)/2];
        int remaining = 0;
        for (int p = 3; p <= bound; p += 2) {
            if (composite[p/2]) continue;
            ++remaining;
            if (p <= bound/p)
                for (int j = p*p; j <= bound; j += 2*p) composite[j/2] = true;
        }

        // Count odd primes in (p, q] without storing a list of primes.
        long total = 0;
        int q = bound%2 == 1 ? bound : bound-1;
        for (int p = 2; remaining > 0; p = p == 2 ? 3 : p+2) {
            if (p != 2) {
                if (composite[p/2]) continue;
                --remaining;
            }
            double logP = Math.log(p);
            while (q > p) {
                if (!composite[q/2]) {
                    double first = q*logP;
                    if (first <= limit && first+p*Math.log(q) <= limit) break;
                    --remaining;
                }
                q -= 2;
            }
            total += remaining;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(800800, 800800));
    }
}
