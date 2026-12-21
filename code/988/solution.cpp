#include <iostream>
#include <vector>
using I = long long;

I solve(int a, int b) {
    std::vector<I> counts(a+1), sums(a+1);
    counts[a] = 1;
    for (int i = 1; i < b; ++i) {
        I count = 0, total = 0;
        for (int j = a; j > 0; --j) {
            int x = a*b-i*a-j*b;
            I oldCount = counts[j], oldSum = sums[j];
            if (x > 0) {
                counts[j] += count;
                sums[j] += total+count*x;
            }
            count += oldCount;
            total += oldSum;
        }
    }
    I answer = 0;
    for (I value : sums) answer += value;
    return answer;
}

int main() {
    std::cout << solve(19, 53) << '\n';
}
