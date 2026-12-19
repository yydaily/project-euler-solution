import java.util.Locale;

class Solver {
    public static void main(String[] args) {
        final int order = 10;
        // State d ends in one d, state 10+d ends in two copies.
        double[][] moment = new double[20][order+1];
        for (int s = 0; s < 20; ++s) moment[s][0] = s < 10 ? 110 : 100;
        for (int k = 1; k <= order; ++k) {
            double scale = Math.pow(10, -k-1);
            double[] base = new double[20], values = new double[20];
            for (int s = 0; s < 20; ++s) {
                for (int d = 0; d < 10; ++d) {
                    if (s == 10+d) continue;
                    int next = s == d ? 10+d : d;
                    int choose = 1;
                    for (int j = 0; j < k; ++j) {
                        base[s] += choose * Math.pow(d, k-j) * moment[next][j];
                        choose = choose * (k-j) / (j+1);
                    }
                }
                base[s] *= scale;
            }
            // Only the degree-k term is unknown. The contraction factor is <= 0.1.
            for (int step = 0; step < 20; ++step) {
                double sum = 0;
                for (int d = 0; d < 10; ++d) sum += values[d];
                double[] old = values.clone();
                for (int s = 0; s < 20; ++s)
                    values[s] = base[s] + scale * (sum - old[s%10] + (s < 10 ? old[s+10] : 0));
            }
            for (int s = 0; s < 20; ++s) moment[s][k] = values[s];
        }

        double sum = 0;
        for (int n = 1; n < 100; ++n) sum += 1.0 / n;
        for (int n = 100; n < 1000; ++n) {
            if (n % 111 == 0) continue;
            int state = n%10 + (n%10 == n/10%10 ? 10 : 0);
            double value = 0;
            for (int k = order; k >= 0; --k) value = (moment[state][k] - value) / n;
            sum += value;
        }
        System.out.printf(Locale.ROOT, "%.10f%n", sum);
    }
}
