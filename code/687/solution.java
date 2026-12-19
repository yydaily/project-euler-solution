class Solver {
    static int choose(int n, int k) {
        int result = 1;
        for (int i = 1; i <= k; ++i) result = result*(n-i+1)/i;
        return result;
    }

    static double solve() {
        int[] primes = {2, 3, 5, 7, 11, 13};
        double[] poly = new double[43];
        poly[0] = 1;
        double ans = 0;
        for (int k = 0; k <= 13; ++k) {
            double probability = 0, factor = 1;
            for (int j = 0; j <= 3*k; ++j) {
                probability += poly[j]*factor;
                factor /= 52-j;
            }
            int weight = 0;
            for (int p : primes) {
                int b = 13-p;
                if (b <= k) weight += ((k-b)%2 == 0 ? 1 : -1)*choose(k, b);
            }
            ans += weight*choose(13, k)*probability;
            double[] next = new double[43];
            for (int j = 0; j <= 3*k; ++j) {
                next[j+1] += 12*poly[j];
                next[j+2] -= 36*poly[j];
                next[j+3] += 24*poly[j];
            }
            poly = next;
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve());
    }
}
