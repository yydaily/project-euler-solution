class Solver {
    static final int w[] = {1, 3, 2, 6, 4, 5};
    static long[][] ban = new long[6][10];

    static long count(int length, int i, long used, int need) {
        if (i >= length-1 || i >= 6) return need % 7 == 0 ? 1 : 0;
        long total = 0;
        for (int x = 0; x < 10; ++x) {
            if ((used >> (10*i+x) & 1) != 0) continue;
            long blocked = used | ban[i][x];
            if (i + 6 >= length-1) {
                total += count(length, i+1, blocked, need-w[i]*x);
            } else {
                for (int y = x; y < 10; ++y) {
                    if ((used >> (10*i+y) & 1) != 0) continue;
                    int ways = x == y ? 1 : 2;
                    total += ways * count(length, i+1, blocked | ban[i][y], need-w[i]*(x+y));
                }
            }
        }
        return total;
    }

    static long solve(int digits) {
        long total = 0;
        for (int r = 1; r <= 6; ++r) {
            for (int i = 0; i < 6; ++i) {
                for (int x = 0; x < 10; ++x) {
                    ban[i][x] = 0;
                    for (int j = 0; j < 6; ++j)
                        for (int y = 0; y < 10; ++y)
                            if ((r + (y-x)*(w[i]-w[j])) % 7 == 0)
                                ban[i][x] |= 1L << (10*j+y);
                }
            }
            for (int length = 1; length <= digits; ++length) {
                int top = (length-1) % 6;
                for (int x = 1; x < 10; ++x) {
                    // Zero cannot move to the leading position.
                    long used = ban[top][x] & ~((1L << 60) / 1023);
                    total += count(length, 0, used, r-x*w[top]);
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(13));
    }
}
