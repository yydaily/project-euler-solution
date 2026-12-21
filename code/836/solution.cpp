#include <iostream>
#include <sstream>
#include <string>
std::string solve() {
    std::istringstream words("affine plane radically integral local field open oriented line section jacobian orthogonal kernel embedding");
    std::string answer, word;
    while (words >> word) answer += word.front();
    return answer;
}

int main() {
    std::cout << solve() << '\n';
}
