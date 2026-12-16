class Solver {
    public static void main(String[] args) {
        final int target = 100;
        long[] ways = new long[target + 1];
        ways[0] = 1;
        // Exclude the single-part partition [target].
        for (int part = 1; part < target; part++)
            for (int sum = part; sum <= target; sum++)
                ways[sum] += ways[sum - part];
        System.out.println(ways[target]);
    }
}
