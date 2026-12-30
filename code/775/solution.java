class Solver {
    static long layer(long t) {
        long k = (long)Math.sqrt((double)t);
        long r = t-k*k;
        return k*(8*k*k+3*k+1)/3 + 2*((2*k+1)*r + (r > k ? r-k : 0));
    }

    static long solve(long n) {
        final long mod = 1000000007;
        long side = 0, high = n+1;
        while (high-side > 1) {
            long mid = (side+high)/2;
            if (mid <= n/mid/mid) side = mid;
            else high = mid;
        }
        // Sum of minimum areas for all volumes through side^3.
        long sum = (108*side+15)%mod;
        sum = (sum*side+40)%mod;
        sum = (sum*side+15)%mod;
        sum = (sum*side+2)%mod;
        sum = sum*side%mod*233333335%mod;
        long total = 3*(n%mod)%mod*((n+1)%mod)%mod - sum;
        long volume = side*side*side, area = 6*side*side;
        for (int phase = 0; phase < 3 && volume < n; ++phase) {
            long face = (side + phase/2)*(side + (phase+1)/2);
            long t = Math.min(n-volume, face);
            total = (total - (area%mod)*(t%mod) - layer(t)) % mod;
            volume += t;
            area += 4*side + 2*phase;
        }
        return (total + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
