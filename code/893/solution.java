class Solver {
    static int solve(int n) {
        int digits[] = {6,2,5,5,4,5,6,3,7,6};
        byte[] product = new byte[n+1];
        for (int i = 1; i <= n; ++i)
            product[i] = (byte)(product[i/10] + digits[i%10]);
        for (int i = 2; i <= n/2; ++i)
            for (int j = 2; j <= i && j <= n/i; ++j)
                product[i*j] = (byte)Math.min(product[i*j], product[i]+product[j]+2);

        int largest = 0;
        for (int c : product) largest = Math.max(largest, c);
        int[] used = new int[largest+1];
        for (int i = 1; i <= n; ++i)
            if (2*product[i]+2 < largest) ++used[product[i]];
        int[][] groups = new int[largest+1][];
        for (int c = 0; c <= largest; ++c) {
            groups[c] = new int[used[c]];
            used[c] = 0;
        }
        int total = 0;
        for (int i = 1; i <= n; ++i) {
            int value = product[i];
            for (int c = 2; 2*c+2 < value; ++c)
                for (int k = 0; k < used[c]; ++k)
                    value = Math.min(value, c+2+product[i-groups[c][k]]);
            if (value == product[i] && 2*value+2 < largest)
                groups[value][used[value]++] = i;
            product[i] = (byte)value;
            total += value;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
