class Solver {
    static long countGrids(int limit) {
        boolean[] composite = new boolean[limit];
        for (int p = 3; p * p < limit; p += 2) {
            if (composite[p]) continue;
            for (int j = p * p; j < limit; j += 2 * p) composite[j] = true;
        }
        long total = limit > 3 ? 2 : 0;  // 2 by 3 and 3 by 2
        for (int p = 5; p < limit; p += 2) {
            if (!composite[p]) total += (1L * p * p - 1) / 12;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(countGrids(1000000));
    }
}
