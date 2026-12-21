import java.util.Locale;
class Solver {
    static double choose(int n, int k) {
        double value = 1;
        for (int i = 1; i <= k; ++i) value *= (double)(n-i+1)/i;
        return value;
    }

    static String solve(int n) {
        final int horizon = 1000;
        double[] scale = new double[horizon+1];
        scale[0] = 1;
        int[] shift = new int[horizon];
        for (int t = 0; t < horizon; ++t) {
            double r = scale[t]/2;
            shift[t] = r < 1.0/3 ? 1 : 0;
            scale[t+1] = shift[t] == 1 ? 3*r : r;
        }
        double score = 40*n;
        for (int f = 1; f <= n; ++f) {
            for (int u = 1; u <= n; ++u) {
                double odds = (double)u/f;
                double[][] loss = new double[2][21];
                for (int t = horizon; t >= 0; --t) {
                    double r = odds*scale[t]/59049;
                    for (int i = 0; i <= 20; ++i, r *= 3) {
                        double best = 70*Math.min(1.0,r);
                        if (t < horizon && i > 0 && i < 20) {
                            int j = i-shift[t], next = (t+1)%2;
                            best = Math.min(best, 1+r+(loss[next][j]+loss[next][j+1])/2);
                        }
                        loss[t%2][i] = best;
                    }
                }
                double weight = choose(n,f)*choose(n,u)/choose(2*n,f+u);
                score -= weight*loss[0][10]/(1+odds);
            }
        }
        return String.format(Locale.ROOT, "%.6f", score);
    }

    public static void main(String[] args) {
        System.out.println(solve(50));
    }
}
