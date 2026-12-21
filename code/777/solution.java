class Solver {
    static double solve(int n) {
        byte[] mu = new byte[n+1];
        java.util.Arrays.fill(mu, (byte)2);
        mu[1] = 1;
        for (int p = 2; p <= n; ++p) {
            if (mu[p] != 2) continue;
            for (int j = p; j <= n; j += p)
                mu[j] = (byte)(mu[j] == 2 ? -1 : -mu[j]);
            if (p <= n/p)
                for (int j = p*p; j <= n; j += p*p) mu[j] = 0;
        }
        double total = 0, error = 0;
        int[] factors = {1,2,5,10};
        long[] counts = new long[4], sums = new long[4];
        for (int d = 1; d <= n; ++d) {
            if (mu[d] == 0) continue;
            for (int i = 0; i < 4; ++i) {
                long step = d*factors[i], r = n/step;
                counts[i] = r;
                sums[i] = step*r*(r+1)/2;
            }
            double term = 0;
            for (int i = 0; i < 4; ++i) {
                if ((i&1) != 0 && d%2 == 0) continue;
                if ((i&2) != 0 && d%5 == 0) continue;
                double c = counts[0] - (d == 1 ? 1 : 0);
                double s = sums[0] - (d == 1 ? 1 : 0);
                if ((i&1) != 0) { c -= counts[1]; s -= sums[1]; }
                if ((i&2) != 0) { c -= counts[2]; s -= sums[2]; }
                if (i == 3) { c += counts[3]; s += sums[3]; }
                if (i == 0) term += 8*s*s - 12*s*c;
                int sign = i == 0 || i == 3 ? 1 : -1;
                term += sign*(4*c*c + 6*s*c - 6*s*s);
            }
            double y = mu[d]*term - error;
            double next = total + y;
            error = (next-total) - y;
            total = next;
        }
        return total/4;
    }

    public static void main(String[] args) {
        System.out.println(String.format(java.util.Locale.ROOT, "%.9e", solve(1000000)).replace("e+", "e"));
    }
}
