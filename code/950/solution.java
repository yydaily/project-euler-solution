class Solver {
    static final long mod = 1000000000;

    // Return the smallest integer above gap/sqrt(d), capped at coins+1.
    static long price(long gap, long coins, long d) {
        if (gap > 1001*coins) return coins+1;
        long lo = 0, hi = coins+1;
        while (hi-lo > 1) {
            long mid = (lo+hi)/2;
            if (mid*mid*d < gap*gap) lo = mid;
            else hi = mid;
        }
        return hi;
    }

    static long treasure(long n, long coins, long d) {
        long s = Math.min(n, 2*coins+2);
        long pairs = s/2;
        long total = coins*s - pairs*(pairs-1) - (s%2)*pairs;
        long keep = 0;
        while (s < n) {
            long gap = s-2*coins;
            long votes, cost;
            while (true) {
                cost = price(gap, coins, d);
                votes = (s-gap+1)/2;
                if (votes <= coins/cost) break;
                gap = s - 2*(coins/cost);
            }
            long lost = Math.min(gap-1, n-s);
            long a = lost, b = lost+1;
            if (a%2 == 0) a /= 2;
            else b /= 2;
            total = (total + lost%mod*keep + a%mod*(b%mod)) % mod;
            s += gap;
            if (s <= n) {
                keep = coins-votes*cost;
                total += keep;
            }
        }
        return total % mod;
    }

    static long solve() {
        long total = 0;
        for (long c = 10; c <= 1000000; c *= 10)
            total += treasure(10000000000000000L, c+1, c+1);
        return total % mod;
    }

    public static void main(String[] args) {
        System.out.printf("%09d%n", solve());
    }
}
