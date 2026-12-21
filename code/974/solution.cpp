#include <iostream>
#include <string>
using I = long long;
const I CAP = 10000000000000000LL;
I memo[34][32][105];

I countWays(int left, int mask, int rem) {
    if (left == 0) return mask == 31 && rem == 0 ? 1 : 0;
    I known = memo[left][mask][rem];
    if (known > 0) return known-1;
    I sum = 0;
    for (int i = 0; i < 5; ++i) {
        sum += countWays(left-1, mask ^ (1<<i), (rem*10+2*i+1)%105);
        if (sum >= CAP) {
            sum = CAP;
            break;
        }
    }
    memo[left][mask][rem] = sum+1;
    return sum;
}

std::string solve(I rank) {
    int length = 5;
    while (rank > countWays(length,0,0)) {
        rank -= countWays(length,0,0);
        length += 2;
    }
    std::string answer;
    int mask = 0, rem = 0;
    for (int left = length-1; left >= 0; --left) {
        for (int i = 0; i < 5; ++i) {
            int next = (rem*10+2*i+1)%105;
            I size = countWays(left, mask ^ (1<<i), next);
            if (rank > size) rank -= size;
            else {
                answer += char('1'+2*i);
                mask ^= 1<<i;
                rem = next;
                break;
            }
        }
    }
    return answer;
}

int main() {
    std::cout << solve(10000000000000000) << '\n';
}
