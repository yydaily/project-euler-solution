class Solver {
    static long layer(long t) {
        long k = (long)Math.sqrt((double)t);
        long r = t-k*k;
        return k*(8*k*k+3*k+1)/3 + 2*((2*k+1)*r + (r > k ? r-k : 0));
    }

    static long solve(long n) {
        final long mod = 1000000007;
        long volume = 1, area = 6;
        long total = 3*(n%mod)%mod*((n+1)%mod)%mod - area;
        for (long side = 1; volume < n; ++side) {
            for (int phase = 0; phase < 3 && volume < n; ++phase) {
                long face = (side + phase/2)*(side + (phase+1)/2);
                long t = Math.min(n-volume, face);
                total = (total - (area%mod)*(t%mod) - layer(t)) % mod;
                volume += t;
                area += 4*side + 2*phase;
            }
        }
        return (total + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
