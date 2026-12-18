class Solver {
    public static void main(String[] args) {
        // Index by days late (0 or 1) and trailing absences (0, 1 or 2).
        long[][] ways = new long[2][3];
        ways[0][0] = 1;
        for (int day = 0; day < 30; ++day) {
            long[][] next = new long[2][3];
            for (int late = 0; late <= 1; ++late) {
                long[] row = ways[late];
                long sum = row[0] + row[1] + row[2];
                next[late][0] += sum;  // On time
                next[late][1] = row[0];
                next[late][2] = row[1];
                if (late == 0) next[1][0] += sum;  // First late day
            }
            ways = next;
        }
        long total = 0;
        for (long[] row : ways) total += row[0] + row[1] + row[2];
        System.out.println(total);
    }
}
