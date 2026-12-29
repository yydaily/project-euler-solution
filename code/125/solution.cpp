#include <iostream>
#include <numeric>
#include <unordered_set>

bool isPalindrome(int value) {
    int reversed = 0;
    for (int n = value; n > 0; n /= 10)
        reversed = reversed * 10 + n % 10;
    return reversed == value;
}

int main() {
    constexpr int limit = 100000000;
    std::unordered_set<int> palindromes;
    for (int i = 1; i * i + (i + 1) * (i + 1) < limit; ++i) {
        int sum = i * i;
        for (int j = i + 1; ; ++j) {
            sum += j * j;
            if (sum >= limit)
                break;
            // Every eight-digit palindrome is divisible by 11.
            if (sum >= 10'000'000 && sum < 100'000'000 && sum % 11 != 0)
                continue;
            if (isPalindrome(sum))
                palindromes.insert(sum);
        }
    }
    std::cout << std::accumulate(palindromes.begin(), palindromes.end(), 0LL) << '\n';
}
