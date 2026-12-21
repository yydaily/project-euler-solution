class Solver {
    static int gcd(int a, int b) {
        return b == 0 ? a : gcd(b,a%b);
    }

    static long solve(int n) {
        long total = 0;
        for (int p = 1; p*p < 4*n; ++p) {
            for (int q = p/4+1; q*q < n; ++q) {
                int sum = p*(5*q-p);
                if (sum > n) break;
                if (q*q >= sum || q*q <= sum-p*q) continue;
                if (gcd(p,q) != 1) continue;
                long k = n/sum;
                total += sum*k*(k+1)/2;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
