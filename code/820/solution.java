class Solver {
    static long power(int n, long mod) {
        long result = 1, base = 10;
        while (n > 0) {
            if (n%2 == 1) result = result*base%mod;
            base = base*base%mod;
            n /= 2;
        }
        return result;
    }

    static long solve(int n) {
        long sum = 0;
        for (int k = n/2+1; k <= n; ++k) {
            long residue = power(n, 10*k);
            // One residue covers k and all its successive exact halvings.
            for (int d = k; ; d /= 2) {
                sum += residue/d%10;
                if (d%2 == 1) break;
            }
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
