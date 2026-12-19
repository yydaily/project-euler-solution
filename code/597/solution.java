class Solver {
    static double solve(int n, int length) {
        double[] local = new double[n+1], race = new double[n+1];
        local[0] = race[0] = 1;
        for (int size = 1; size <= n; ++size) {
            for (int kind = 0; kind < 2; ++kind) {
                double[] table = kind == 0 ? local : race;
                int first = kind == 0 ? 40*size : length-40*(n-size);
                double sum = 0;
                for (int i = 0; i < size; ++i) {
                    double term = (first-40*i)*local[i]*table[size-1-i];
                    sum += i%2 == 0 ? term : -term;
                }
                table[size] = sum/(size*(first-20*(size-1)));
            }
        }
        return (1 + race[n])/2;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve(13, 1800));
    }
}
