class Solver {
    static double solve(int days, int gap, int group) {
        int size = 1;
        for (int i = 0; i < gap; ++i) size *= group;
        int[] used = new int[size], index = new int[size];
        int states = 0;
        for (int s = 0; s < size; ++s) {
            used[s] = used[s/group] + s%group;
            if (used[s] < group) index[s] = states++;
        }
        int[] from = new int[states*group], to = new int[states*group], add = new int[states*group];
        int edges = 0;
        for (int s = 0; s < size; ++s) {
            for (int t = 0; t+used[s] < group; ++t) {
                from[edges] = index[s];
                to[edges] = index[(s*group+t)%size];
                add[edges++] = t;
            }
        }

        int width = days*(group-1)/(gap+1);
        double[][] weight = new double[group][width];
        for (int k = 0; k < width; ++k) {
            weight[0][k] = 1;
            for (int t = 1; t < group; ++t)
                weight[t][k] = weight[t-1][k]*(k+t)/(t*days);
        }

        double[] current = new double[states*width], next = new double[states*width];
        // Fix the first person's birthday on day one. Count only the others.
        double total = 1;
        for (int s = 0; s < size; ++s) {
            if (used[s] >= group-1) continue;
            int start = index[s];
            java.util.Arrays.fill(current, 0);
            for (int t = 1; t+used[s] < group && t <= width; ++t) {
                int j = index[(s*group+t)%size];
                current[j*width+t-1] = weight[t-1][0];
            }
            for (int day = 1; day < days; ++day) {
                int limit = Math.min(width, (day/(gap+1)+1)*(group-1));
                java.util.Arrays.fill(next, 0);
                for (int e = 0; e < edges; ++e) {
                    int i = from[e]*width, j = to[e]*width, t = add[e];
                    for (int k = 0; k+t < limit; ++k)
                        next[j+k+t] += current[i+k]*weight[t][k];
                }
                double[] temp = current; current = next; next = temp;
            }
            // Equal initial and final states enforce the year boundary.
            for (int k = 0; k < width; ++k) total += current[start*width+k];
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(365, 7, 4));
    }
}
