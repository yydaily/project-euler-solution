class Solver {
    static int step(int mu, int sign) {
        return mu == 0 ? 0 : (mu == sign ? 100 : -99);
    }

    static long inversions(byte[] mu, int sign) {
        int low = 0, high = 0, sum = 0;
        for (byte x : mu) {
            sum += step(x, sign);
            if (sum < low) low = sum;
            if (sum > high) high = sum;
        }
        // Index larger prefix values first so we query strictly larger values.
        int[] tree = new int[high-low+2];
        long count = 0;
        sum = 0;
        for (byte x : mu) {
            sum += step(x, sign);
            int index = high-sum+1;
            for (int i = index-1; i > 0; i -= i & -i) count += tree[i];
            for (int i = index; i < tree.length; i += i & -i) tree[i]++;
        }
        return count;
    }

    static long solve(int n) {
        byte[] mu = new byte[n+1];
        boolean[] composite = new boolean[n+1];
        for (int i = 1; i <= n; i++) mu[i] = 1;
        for (int p = 2; p <= n; p++) {
            if (composite[p]) continue;
            for (int j = p; j <= n; j += p) {
                mu[j] *= -1;
                if (j > p) composite[j] = true;
            }
            if (p <= n/p)
                for (int j = p*p; j <= n; j += p*p) mu[j] = 0;
        }
        return (long)n*(n+1)/2-inversions(mu, 1)-inversions(mu, -1);
    }

    public static void main(String[] args) {
        System.out.println(solve(20000000));
    }
}
