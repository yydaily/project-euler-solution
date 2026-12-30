class Solver {
    static java.util.Set<Long> seen = new java.util.HashSet<>();

    static long extend(long p, long n, long sigma, long power3, long limit) {
        if (n%p == 0) return 0;
        long bound = limit/n, total = 0, power = p, factor = p+1;
        while (power <= bound) {
            total += visit(n*power, sigma*factor, power3, limit);
            if (power > bound/p) break;
            power *= p;
            factor += power;
        }
        return total;
    }

    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }

    static long visit(long n, long sigma, long power3, long limit) {
        if (sigma%power3 == 0 || !seen.add(n)) return 0;
        long m = n/power3, missing = m/gcd(m, sigma);
        long total = missing == 1 ? n : 0;
        long bound = limit/n;
        // The remaining factor R has sigma(R) < 3*R <= 3*bound.
        if (bound < 5 || missing >= 3*bound) return total;

        // Only new primes dividing the current divisor sum need to be tried.
        long x = sigma;
        while (x%2 == 0) x /= 2;
        while (x%3 == 0) x /= 3;
        for (long p = 5; p <= bound && p*p <= x; p += 2) {
            if (x%p != 0) continue;
            total += extend(p, n, sigma, power3, limit);
            while (x%p == 0) x /= p;
        }
        if (x >= 5 && x <= bound) total += extend(x, n, sigma, power3, limit);
        return total;
    }

    static long solve(long limit) {
        long ans = 0;
        for (long three = 3; three <= limit; three *= 3) {
            for (long two = 1; two*three <= limit; two *= 2) {
                long sigma = (2*two-1)*((3*three-1)/2);
                seen.clear(); // The exponents of 2 and 3 never change.
                ans += visit(two*three, sigma, three, limit);
            }
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
