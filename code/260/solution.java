class Solver {
    static final int N = 1000;
    static boolean[][] pair = new boolean[N + 1][N + 1];
    static boolean[][] fixed = new boolean[N + 1][N + 1];
    static boolean[][] gaps = new boolean[N + 1][N + 1];

    public static void main(String[] args) {
        long total = 0;
        for (int x = 0; x <= N; ++x) {
            for (int y = x; y <= N; ++y) {
                if (pair[x][y]) continue;
                for (int z = y; z <= N; ++z) {
                    // Invariants of moves on one, two or three piles.
                    if (pair[x][z] || pair[y][z]) continue;
                    if (fixed[x][z - y] || fixed[y][z - x] || fixed[z][y - x]) continue;
                    if (gaps[y - x][z - x]) continue;
                    total += x + y + z;
                    pair[x][y] = pair[x][z] = pair[y][z] = true;
                    fixed[x][z - y] = fixed[y][z - x] = fixed[z][y - x] = true;
                    gaps[y - x][z - x] = true;
                    break;  // Larger z can move to this losing position.
                }
            }
        }
        System.out.println(total);
    }
}
