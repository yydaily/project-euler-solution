class Solver {
    static final int MOD = 1000000000;

    static int[] joinBlocks(int[] left, int[] right, int shift) {
        int[] result = new int[24 * 23];
        for (int i = 0; i < 24 * 23; ++i) {
            if (left[i] == 0)
                continue;
            int a = i / 23, base = i % 23 * shift;
            for (int j = 0; j < (24 - a) * 23; ++j) {
                int key = (a + j / 23) * 23 + (base + j) % 23;
                result[key] = (int) ((result[key] + (long) left[i] * right[j]) % MOD);
            }
        }
        return result;
    }

    static int solve() {
        long length = 1;
        for (int i = 0; i < 12; ++i)
            length *= 11;
        int[] result = new int[24 * 23], block = new int[24 * 23];
        result[0] = 1;
        for (int d = 0; d <= 9; ++d)
            block[d * 23 + d] = 1;
        int shift = 10;
        while (length > 0) {
            if (length % 2 == 1)
                result = joinBlocks(result, block, shift);
            length /= 2;
            if (length > 0) {
                block = joinBlocks(block, block, shift);
                shift = shift * shift % 23;
            }
        }
        return result[23 * 23];
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
