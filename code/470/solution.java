class Solver {
    static long solve(int n) {
        long[][] sums = new long[n+1][n+1];
        long[][] recent = new long[n+1][n+1];
        int[] faces = new int[n];
        double total = 0;
        for (int d = 1; d <= n; d++) {
            // Shift the subsets with maximum d-1 up one. Only entries 0 and 1 change.
            long count = 1;
            for (int k = 1; k < d; k++) {
                recent[k][0] += count;
                recent[k][1] += count*(d-1)*(k+1)/2;
                count = count*(d-1-k)/k;
            }
            // Enumerate only the remaining subsets, containing both 1 and d.
            for (int mask = (1 << (d-1)) | 1; mask < (1 << d); mask += 2) {
                int k = 0;
                for (int x = 1; x <= d; x++)
                    if ((mask & (1 << (x-1))) != 0) faces[k++] = x;
                recent[k][0] += d;
                long num = 0, den = 1;
                for (int t = 1; t <= n; t++) {
                    long gain = 0;
                    for (int i = k-1; i >= 0 && faces[i]*den > num; i--)
                        gain += faces[i]*den-num;
                    den *= k;
                    long m = gain/den;
                    if (m == 0) break;
                    // Sum the marginal profits over all positive integer costs.
                    recent[k][t] += m*gain - m*(m+1)/2*den;
                    num = k*num+gain;
                }
            }
            for (int k = 1; k <= d; k++)
                for (int t = 0; t <= n; t++) sums[k][t] += recent[k][t];
            if (d < 4) continue;
            double visits = 0;
            long choose = 1;
            for (int k = 1; k <= d; k++) {
                visits += 1.0/choose;
                double rewards = 0;
                for (int t = n; t >= 0; t--) rewards = rewards/k+sums[k][t];
                total += visits*rewards;
                choose = choose*(d-k)/k;
            }
        }
        return Math.round(total);
    }

    public static void main(String[] args) {
        System.out.println(solve(20));
    }
}
