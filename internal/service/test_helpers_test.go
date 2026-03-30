package service

import (
	"context"
	"errors"
	"mime/multipart"
	"sort"
	"strings"

	"missay_Go_rag/internal/model"
)

type stubFileStore struct {
	savePath   string
	saveErr    error
	deleteErr  error
	deleted    []string
	saveCalled bool
}

func (s *stubFileStore) Save(ctx context.Context, fileHeader *multipart.FileHeader) (string, error) {
	s.saveCalled = true
	if s.saveErr != nil {
		return "", s.saveErr
	}
	return s.savePath, nil
}

func (s *stubFileStore) Delete(ctx context.Context, path string) error {
	s.deleted = append(s.deleted, path)
	return s.deleteErr
}

type stubDocumentRepo struct {
	docs            map[string]model.Document
	createErr       error
	updateErrByCall map[int]error
	getErr          error
	listErr         error
	deleteErr       error
	updateCalls     int
}

func newStubDocumentRepo() *stubDocumentRepo {
	return &stubDocumentRepo{
		docs:            make(map[string]model.Document),
		updateErrByCall: make(map[int]error),
	}
}

func (r *stubDocumentRepo) Create(ctx context.Context, doc model.Document) error {
	if r.createErr != nil {
		return r.createErr
	}
	if _, ok := r.docs[doc.ID]; ok {
		return errors.New("document already exists")
	}
	r.docs[doc.ID] = doc
	return nil
}

func (r *stubDocumentRepo) Update(ctx context.Context, doc model.Document) error {
	r.updateCalls++
	if err, ok := r.updateErrByCall[r.updateCalls]; ok {
		return err
	}
	if _, ok := r.docs[doc.ID]; !ok {
		return errors.New("document not found")
	}
	r.docs[doc.ID] = doc
	return nil
}

func (r *stubDocumentRepo) GetByID(ctx context.Context, id string) (model.Document, error) {
	if r.getErr != nil {
		return model.Document{}, r.getErr
	}
	doc, ok := r.docs[id]
	if !ok {
		return model.Document{}, errors.New("document not found")
	}
	return doc, nil
}

func (r *stubDocumentRepo) List(ctx context.Context) ([]model.Document, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	out := make([]model.Document, 0, len(r.docs))
	for _, doc := range r.docs {
		out = append(out, doc)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (r *stubDocumentRepo) Delete(ctx context.Context, id string) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	if _, ok := r.docs[id]; !ok {
		return errors.New("document not found")
	}
	delete(r.docs, id)
	return nil
}

func (r *stubDocumentRepo) onlyDocument() model.Document {
	for _, doc := range r.docs {
		return doc
	}
	return model.Document{}
}

type stubDocumentJobRepo struct {
	jobs       map[string]model.DocumentJob
	createErr  error
	updateErr  error
	getErr     error
	pendingErr error
	deleteErr  error
}

func newStubDocumentJobRepo() *stubDocumentJobRepo {
	return &stubDocumentJobRepo{jobs: make(map[string]model.DocumentJob)}
}

func (r *stubDocumentJobRepo) Create(ctx context.Context, job model.DocumentJob) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.jobs[job.ID] = job
	return nil
}

func (r *stubDocumentJobRepo) Update(ctx context.Context, job model.DocumentJob) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	if _, ok := r.jobs[job.ID]; !ok {
		return errors.New("document job not found")
	}
	r.jobs[job.ID] = job
	return nil
}

func (r *stubDocumentJobRepo) GetByID(ctx context.Context, id string) (model.DocumentJob, error) {
	if r.getErr != nil {
		return model.DocumentJob{}, r.getErr
	}
	job, ok := r.jobs[id]
	if !ok {
		return model.DocumentJob{}, errors.New("document job not found")
	}
	return job, nil
}

func (r *stubDocumentJobRepo) GetByDocumentID(ctx context.Context, documentID string) (model.DocumentJob, error) {
	if r.getErr != nil {
		return model.DocumentJob{}, r.getErr
	}
	for _, job := range r.jobs {
		if job.DocumentID == documentID {
			return job, nil
		}
	}
	return model.DocumentJob{}, errors.New("document job not found")
}

func (r *stubDocumentJobRepo) ListPending(ctx context.Context, limit int) ([]model.DocumentJob, error) {
	if r.pendingErr != nil {
		return nil, r.pendingErr
	}
	jobs := make([]model.DocumentJob, 0)
	for _, job := range r.jobs {
		if job.Status == model.DocumentJobQueued {
			jobs = append(jobs, job)
		}
	}
	sort.Slice(jobs, func(i, j int) bool {
		return jobs[i].CreatedAt.Before(jobs[j].CreatedAt)
	})
	if limit > 0 && len(jobs) > limit {
		jobs = jobs[:limit]
	}
	return jobs, nil
}

func (r *stubDocumentJobRepo) DeleteByDocumentID(ctx context.Context, documentID string) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	for id, job := range r.jobs {
		if job.DocumentID == documentID {
			delete(r.jobs, id)
		}
	}
	return nil
}

type stubParser struct {
	parseResult model.ParseResult
	parseErr    error
	supported   map[string]bool
}

func (p *stubParser) Supports(ext string) bool {
	if len(p.supported) == 0 {
		return true
	}
	return p.supported[ext]
}

func (p *stubParser) Parse(ctx context.Context, filePath string) (model.ParseResult, error) {
	if p.parseErr != nil {
		return model.ParseResult{}, p.parseErr
	}
	return p.parseResult, nil
}

type stubChunker struct {
	chunks []model.Chunk
	err    error
}

func (c *stubChunker) Split(ctx context.Context, doc model.Document, parsed model.ParseResult) ([]model.Chunk, error) {
	if c.err != nil {
		return nil, c.err
	}
	return c.chunks, nil
}

type stubEmbedder struct {
	vectors [][]float64
	err     error
}

func (e *stubEmbedder) EmbedTexts(ctx context.Context, texts []string) ([][]float64, error) {
	if e.err != nil {
		return nil, e.err
	}
	return e.vectors, nil
}

type stubVectorStore struct {
	upsertErr   error
	searchErr   error
	deleteErr   error
	searchHits  []model.ScoredChunk
	upserted    []model.EmbeddedChunk
	deletedDocs []string
	lastSearch  model.SearchOptions
}

func (s *stubVectorStore) Upsert(ctx context.Context, chunks []model.EmbeddedChunk) error {
	s.upserted = append([]model.EmbeddedChunk(nil), chunks...)
	return s.upsertErr
}

func (s *stubVectorStore) Search(ctx context.Context, query []float64, opt model.SearchOptions) ([]model.ScoredChunk, error) {
	s.lastSearch = opt
	if s.searchErr != nil {
		return nil, s.searchErr
	}
	return append([]model.ScoredChunk(nil), s.searchHits...), nil
}

func (s *stubVectorStore) DeleteByDocumentID(ctx context.Context, documentID string) error {
	s.deletedDocs = append(s.deletedDocs, documentID)
	return s.deleteErr
}

type stubPromptBuilder struct {
	prompt string
	err    error
}

func (p *stubPromptBuilder) BuildAnswerPrompt(question string, refs []model.ScoredChunk) (string, error) {
	if p.err != nil {
		return "", p.err
	}
	return p.prompt, nil
}

type stubLLM struct {
	response model.LLMResponse
	err      error
}

func (l *stubLLM) Generate(ctx context.Context, prompt string, opt model.GenerateOptions) (model.LLMResponse, error) {
	if l.err != nil {
		return model.LLMResponse{}, l.err
	}
	return l.response, nil
}

type stubUserRepo struct {
	users         map[string]model.User
	createErr     error
	getByIDErr    error
	getByEmailErr error
	getByNameErr  error
}

func newStubUserRepo() *stubUserRepo {
	return &stubUserRepo{
		users: make(map[string]model.User),
	}
}

func (r *stubUserRepo) Create(ctx context.Context, user model.User) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.users[user.ID] = user
	return nil
}

func (r *stubUserRepo) GetByID(ctx context.Context, id string) (model.User, error) {
	if r.getByIDErr != nil {
		return model.User{}, r.getByIDErr
	}
	user, ok := r.users[id]
	if !ok {
		return model.User{}, errors.New("user not found")
	}
	return user, nil
}

func (r *stubUserRepo) GetByEmail(ctx context.Context, email string) (model.User, error) {
	if r.getByEmailErr != nil {
		return model.User{}, r.getByEmailErr
	}
	email = strings.ToLower(strings.TrimSpace(email))
	for _, user := range r.users {
		if strings.ToLower(strings.TrimSpace(user.Email)) == email {
			return user, nil
		}
	}
	return model.User{}, errors.New("user not found")
}

func (r *stubUserRepo) GetByUsername(ctx context.Context, username string) (model.User, error) {
	if r.getByNameErr != nil {
		return model.User{}, r.getByNameErr
	}
	username = strings.ToLower(strings.TrimSpace(username))
	for _, user := range r.users {
		if strings.ToLower(strings.TrimSpace(user.Username)) == username {
			return user, nil
		}
	}
	return model.User{}, errors.New("user not found")
}

type stubPasswordHasher struct {
	hashValue string
	hashErr   error
	matchErr  error
}

func (h *stubPasswordHasher) Hash(password string) (string, error) {
	if h.hashErr != nil {
		return "", h.hashErr
	}
	if h.hashValue != "" {
		return h.hashValue, nil
	}
	return "hashed:" + password, nil
}

func (h *stubPasswordHasher) Compare(hash string, password string) error {
	if h.matchErr != nil {
		return h.matchErr
	}
	if hash == "hashed:"+password || hash == password {
		return nil
	}
	return errors.New("password mismatch")
}

type stubTokenManager struct {
	token  string
	err    error
	claims model.AuthClaims
}

func (m *stubTokenManager) IssueToken(user model.User) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	if m.token != "" {
		return m.token, nil
	}
	return "token-" + user.ID, nil
}

func (m *stubTokenManager) ParseToken(token string) (model.AuthClaims, error) {
	if m.err != nil {
		return model.AuthClaims{}, m.err
	}
	return m.claims, nil
}
