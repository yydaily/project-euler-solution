class Solver {
    static boolean prime(int p) {
        for (int d = 3; d*d <= p; d += 2)
            if (p % d == 0) return false;
        return true;
    }

    static long solve(int k) {
        final long mod = 1000000007;
        long product = 1, phi = 1;
        long[] w = {1,0,0,0};
        for (int p = 7; k > 0; p += 10) {
            if (!prime(p)) continue;
            --k;
            product = product*p % mod;
            phi = phi*(p-1) % mod;
            long last = w[3];
            for (int i = 3; i > 0; --i) w[i] = (w[i]-w[i-1]+mod)%mod;
            w[0] = (w[0]-last+mod)%mod;
        }
        long correction = 2*w[0]-4*w[1]-2*w[2]+4*w[3];
        return product*((5*phi+correction+6*mod)%mod)%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(97));
    }
}
