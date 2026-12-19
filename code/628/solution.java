class Solver {
    static long solve(int n) {
        final int mod = 1008691207;
        long factorial = 1, total = 1;
        for (int i = 1; i < n; ++i) {
            factorial = factorial*i % mod;
            total += factorial;
            if (total >= mod) total -= mod;
        }
        return ((n-3)*total+2) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
