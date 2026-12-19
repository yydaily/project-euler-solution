class Solver {
    static final int MOD = 1000000007;

    static long power(long a, long e) {
        long result = 1;
        for (; e > 0; e /= 2) {
            if (e%2 == 1) result = result*a%MOD;
            a = a*a%MOD;
        }
        return result;
    }

    static long solve(int k, long n) {
        int[] inv = new int[k+1];
        inv[1] = 1;
        long exponent = (n+1)%(MOD-1);
        long total = 0, choose = 1;
        for (int j = 0; j < k; ++j) {
            if (j >= 2) inv[j] = MOD-(int)((long)(MOD/j)*inv[MOD%j]%MOD);
            if (j > 0) choose = choose*(k+1-j)%MOD*inv[j]%MOD;
            long words = 1;
            if (j == 1) words = (n+1)%MOD;
            else if (j >= 2) words = (power(j, exponent)-1)*inv[j-1]%MOD;
            long weight = (k-j)%2 == 1 ? choose : -choose;
            total += weight*words%MOD;
        }
        return (total%MOD+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000, 1000000000000L));
    }
}
