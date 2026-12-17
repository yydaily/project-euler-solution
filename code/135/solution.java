class Solver {
    public static void main(String[] args) {
        final int limit = 1_000_000;
        int[] count = new int[limit];
        // u = 4d - y, so n = u(4d - u) and z = 3d - u > 0.
        for (int u = 1; u * u < 3 * limit; u++) {
            int minD = u / 3 + 1;
            int first = u * (4 * minD - u);
            for (int n = first; n < limit; n += 4 * u)
                count[n]++;
        }
        int answer = 0;
        for (int ways : count)
            if (ways == 10)
                answer++;
        System.out.println(answer);
    }
}
