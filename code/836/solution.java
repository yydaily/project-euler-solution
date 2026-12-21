class Solver {
    static String solve() {
        String words = "affine plane radically integral local field open oriented line section jacobian orthogonal kernel embedding";
        StringBuilder answer = new StringBuilder();
        for (String word : words.split(" ")) answer.append(word.charAt(0));
        return answer.toString();
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
